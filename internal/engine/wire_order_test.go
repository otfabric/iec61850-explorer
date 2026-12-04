// SPDX-License-Identifier: MIT

package engine

import (
	"slices"
	"testing"

	"github.com/otfabric/iec61850-explorer/internal/model"
)

// TestWireOrder: since go-mms v1.15.0 the send-side RawHook runs after the
// write, so an answer can be recorded before its request; the wire view
// lists each request before the unit that answers it and leaves everything
// else in the order of capture.
func TestWireOrder(t *testing.T) {
	id := func(n uint32) *uint32 { return &n }
	u := func(seq uint64, dir, assoc, kind string, invoke *uint32) model.WireUnit {
		w := model.WireUnit{Seq: seq, Direction: dir, Association: assoc}
		if kind != "" {
			w.PDU = &model.WirePDU{Kind: kind, InvokeID: invoke}
		}
		return w
	}
	const o, c = wireObserve, wireCommission
	for name, tc := range map[string]struct {
		in   []model.WireUnit
		want []uint64
	}{
		"answer first": {
			in:   []model.WireUnit{u(1, "recv", o, "confirmed-response", id(5)), u(2, "send", o, "confirmed-request", id(5))},
			want: []uint64{2, 1},
		},
		"in order": {
			in:   []model.WireUnit{u(1, "send", o, "confirmed-request", id(5)), u(2, "recv", o, "confirmed-response", id(5))},
			want: []uint64{1, 2},
		},
		"error answers": {
			in:   []model.WireUnit{u(1, "recv", o, "confirmed-error", id(7)), u(2, "send", o, "confirmed-request", id(7))},
			want: []uint64{2, 1},
		},
		"initiate": {
			in:   []model.WireUnit{u(1, "recv", o, "initiate-response", nil), u(2, "send", o, "initiate-request", nil)},
			want: []uint64{2, 1},
		},
		"conclude error": {
			in:   []model.WireUnit{u(1, "recv", o, "conclude-error", nil), u(2, "send", o, "conclude-request", nil)},
			want: []uint64{2, 1},
		},
		"cancel by invoke ID": {
			in: []model.WireUnit{
				u(1, "recv", o, "cancel-response", id(3)), u(2, "send", o, "cancel-request", id(4)), u(3, "send", o, "cancel-request", id(3)),
			},
			want: []uint64{3, 1, 2},
		},
		"interleaved": {
			in: []model.WireUnit{
				u(1, "send", o, "confirmed-request", id(1)), u(2, "recv", o, "confirmed-response", id(2)),
				u(3, "send", o, "confirmed-request", id(2)), u(4, "recv", o, "confirmed-response", id(1)),
			},
			want: []uint64{1, 3, 2, 4},
		},
		"reused invoke ID": {
			in: []model.WireUnit{
				u(1, "send", o, "confirmed-request", id(1)), u(2, "recv", o, "confirmed-response", id(1)),
				u(3, "recv", o, "confirmed-response", id(1)), u(4, "send", o, "confirmed-request", id(1)),
			},
			want: []uint64{1, 2, 4, 3},
		},
		"other association": {
			in:   []model.WireUnit{u(1, "recv", o, "confirmed-response", id(5)), u(2, "send", c, "confirmed-request", id(5))},
			want: []uint64{1, 2},
		},
		"no request": {
			in:   []model.WireUnit{u(1, "recv", o, "confirmed-response", id(5)), u(2, "send", o, "confirmed-request", id(6))},
			want: []uint64{1, 2},
		},
		"no invoke ID": {
			in:   []model.WireUnit{u(1, "recv", o, "confirmed-response", nil), u(2, "send", o, "confirmed-request", nil)},
			want: []uint64{1, 2},
		},
		"unpaired kinds": {
			in: []model.WireUnit{
				u(1, "recv", o, "unconfirmed", nil), u(2, "recv", o, "reject", id(1)), u(3, "recv", o, "", nil),
				u(4, "recv", o, "confirmed-request", id(1)), u(5, "send", o, "confirmed-response", id(1)), u(6, "send", o, "other-request", nil),
			},
			want: []uint64{1, 2, 3, 4, 5, 6},
		},
	} {
		units := slices.Clone(tc.in)
		wireOrder(units)
		var got []uint64
		for _, w := range units {
			got = append(got, w.Seq)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: order %v, want %v", name, got, tc.want)
		}
	}
}
