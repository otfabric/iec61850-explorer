// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/otfabric/go-mms"

	"github.com/otfabric/iec61850-explorer/internal/model"
	"github.com/otfabric/iec61850-explorer/internal/service"
)

// The wire view: application-to-wire correlation of the Explorer's own
// traffic. go-mms DialOptions.RawHook hands the recorder every ISO unit
// (session SPDU) the client sends and receives; it only observes, it
// cannot change or send anything. Units are kept while an operation runs
// and, when the operation is published, moved to a bounded ring of the
// session; Wire decodes them with go-mms (mms.DecodeTSDU) when asked.
// Units are never logged. go-mms decodes no credential, and the hex of an
// AARQ that carries authentication is withheld.

// Associations of a wire unit.
const (
	wireObserve    = "observe"
	wireCommission = "commission"
)

// maxWireBytes bounds the bytes a session's ring holds.
const maxWireBytes = 4 << 20

// wireUnit is one unit as captured.
type wireUnit struct {
	seq   uint64
	op    uint64
	at    time.Time
	dir   string
	assoc string
	size  int
	// data is nil for a unit larger than model.MaxWireUnitBytes.
	data []byte
}

// wireRing holds the newest units of a session's published operations.
type wireRing struct {
	mu    sync.Mutex
	seq   uint64
	units []wireUnit
	bytes int
	// evicted is the highest operation number whose units were dropped.
	evicted uint64
}

// hook returns the RawHook of an association.
func (r *recorder) hook(assoc string) func(direction string, raw []byte) {
	if r.wire == nil {
		return nil
	}
	return func(direction string, raw []byte) {
		u := wireUnit{at: time.Now().UTC(), dir: direction, assoc: assoc, size: len(raw)}
		if len(raw) <= model.MaxWireUnitBytes {
			u.data = slices.Clone(raw)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.active || len(r.pending) >= model.MaxWireUnits {
			return
		}
		u.op = r.op
		r.pending = append(r.pending, u)
	}
}

// flushTimeout bounds how long commit waits for the units an
// association's client has observed and not yet handed to the hook.
const flushTimeout = time.Second

// setFlush records the function that waits for the observations of an
// association's client (its go-mms FlushObservations); it replaces the
// one of the association's previous client.
func (r *recorder) setFlush(assoc string, f func(context.Context) error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.flush == nil {
		r.flush = map[string]func(context.Context) error{}
	}
	r.flush[assoc] = f
}

// commit moves the running action's units to the ring and returns its
// number, or 0 for a session without a ring. It first waits, at most
// flushTimeout, for the units the clients observed during the action and
// have not yet handed to the hook, without holding r.mu, which the hook
// takes.
func (r *recorder) commit() uint64 {
	r.mu.Lock()
	flush := make([]func(context.Context) error, 0, len(r.flush))
	for _, f := range r.flush {
		flush = append(flush, f)
	}
	r.mu.Unlock()
	if r.wire != nil && len(flush) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
		for _, f := range flush {
			_ = f(ctx) // past the bound, the late units are not kept
		}
		cancel()
	}
	r.mu.Lock()
	units, op := r.pending, r.op
	r.pending = nil
	r.mu.Unlock()
	if r.wire == nil {
		return 0
	}
	r.wire.add(units)
	return op
}

func (w *wireRing) add(units []wireUnit) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, u := range units {
		w.seq++
		u.seq = w.seq
		w.units = append(w.units, u)
		w.bytes += len(u.data)
	}
	for len(w.units) > 0 && (len(w.units) > model.MaxWireUnits || w.bytes > maxWireBytes) {
		w.evicted = max(w.evicted, w.units[0].op)
		w.bytes -= len(w.units[0].data)
		w.units = w.units[1:]
	}
}

// of returns the units of an operation and whether some of them may have
// been dropped.
func (w *wireRing) of(op uint64) ([]wireUnit, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []wireUnit
	for _, u := range w.units {
		if u.op == op {
			out = append(out, u)
		}
	}
	return out, op <= w.evicted
}

// Wire implements service.Service.
func (e *Engine) Wire(_ context.Context, id string, operation uint64) (model.WireView, error) {
	s, err := e.lookup(id)
	if err != nil {
		return model.WireView{}, err
	}
	if s.rec.wire == nil {
		return model.WireView{}, service.Errorf(service.CodeInvalidArgument, "session %s has no association: only live sessions record their traffic", id)
	}
	s.rec.mu.Lock()
	current := s.rec.op
	s.rec.mu.Unlock()
	if operation == 0 || operation > current {
		return model.WireView{}, service.Errorf(service.CodeNotFound, "session %s has no operation %d", id, operation)
	}
	units, evicted := s.rec.wire.of(operation)
	out := model.WireView{SessionID: id, Operation: operation, Units: make([]model.WireUnit, 0, len(units))}
	if evicted {
		out.Note = fmt.Sprintf("the session keeps the newest %d units; older ones of this operation are gone", model.MaxWireUnits)
	}
	for _, u := range units {
		out.Units = append(out.Units, wireUnitOf(u))
	}
	wireOrder(out.Units)
	return out, nil
}

// wireOrder moves each request that was recorded after the unit
// answering it to just before that unit. go-mms (v1.15.0 and later) calls
// the send-side RawHook after the write, on the writing goroutine, so the
// answer, which its reader hands to the receive-side hook, can reach the
// recorder first. Requests and answers pair by association and PDU kind
// (initiate, conclude, cancel, confirmed; a response or an error answers a
// request) and, for confirmed and cancel PDUs, by invoke ID; an answer
// whose request was recorded before it is left in place. Seq keeps the
// order of capture.
func wireOrder(units []model.WireUnit) {
	open := map[wireKey]int{}
	for i := 0; i < len(units); i++ {
		if k, ok := wireKeyOf(units[i], "send"); ok {
			open[k]++
			continue
		}
		k, ok := wireKeyOf(units[i], "recv")
		if !ok {
			continue
		}
		if open[k] > 0 {
			open[k]--
			continue
		}
		for j := i + 1; j < len(units); j++ {
			if rk, ok := wireKeyOf(units[j], "send"); ok && rk == k {
				req := units[j]
				copy(units[i+1:j+1], units[i:j])
				units[i] = req
				i++ // the answer, now at i, has its request
				break
			}
		}
	}
}

// wireKey pairs a request with its answer.
type wireKey struct {
	assoc, kind string
	invokeID    uint32
}

// wireKeyOf returns the pairing key of a request (dir "send") or of an
// answer (dir "recv"), and false for any other unit.
func wireKeyOf(u model.WireUnit, dir string) (wireKey, bool) {
	if u.Direction != dir || u.PDU == nil {
		return wireKey{}, false
	}
	kind, ok := strings.CutSuffix(u.PDU.Kind, "-request")
	if dir == "recv" {
		kind, ok = strings.CutSuffix(u.PDU.Kind, "-response")
		if !ok {
			kind, ok = strings.CutSuffix(u.PDU.Kind, "-error")
		}
	}
	if !ok {
		return wireKey{}, false
	}
	k := wireKey{assoc: u.Association, kind: kind}
	switch kind {
	case "initiate", "conclude":
		return k, true
	case "confirmed", "cancel":
		if u.PDU.InvokeID == nil {
			return wireKey{}, false
		}
		k.invokeID = *u.PDU.InvokeID
		return k, true
	}
	return wireKey{}, false
}

// wireUnitOf decodes a unit with go-mms.
func wireUnitOf(u wireUnit) model.WireUnit {
	out := model.WireUnit{Seq: u.seq, At: u.at, Direction: u.dir, Association: u.assoc, Bytes: u.size}
	if u.data == nil {
		out.DecodeError = fmt.Sprintf("a unit of %d bytes is not kept (at most %d)", u.size, model.MaxWireUnitBytes)
		return out
	}
	c, err := mms.DecodeTSDU(u.data)
	if c != nil {
		out.Session, out.Presentation = c.Session, c.Presentation
		if c.ACSE != nil {
			out.ACSE = c.ACSE.Kind
		}
		out.PDU = pduOf(c.PDU)
	}
	if err != nil {
		out.DecodeError = err.Error()
		if errors.Is(err, mms.ErrNotMMS) {
			out.DecodeError = "not an MMS session unit"
		}
	}
	if c != nil && c.ACSE != nil && c.ACSE.Kind == "AARQ" && c.ACSE.Authentication != "" && c.ACSE.Authentication != "none" {
		out.DecodeError = "the hex is withheld: this AARQ carries authentication (" + c.ACSE.Authentication + ")"
		return out
	}
	shown := u.data
	if len(shown) > model.MaxWireHexBytes {
		shown, out.Truncated = shown[:model.MaxWireHexBytes], true
	}
	out.Hex = hex.EncodeToString(shown)
	return out
}
