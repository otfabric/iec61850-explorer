// SPDX-License-Identifier: MIT

// Package engine is the one Go implementation of service.Service: it owns the
// sessions, the MMS associations and the event stream. The desktop GUI runs
// it in-process; the daemon serves it over HTTP.
//
// Every MMS client is created with the read-only allow-list of
// internal/readonly, so the engine cannot send a state-changing service even
// by mistake.
package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	iec61850 "github.com/otfabric/go-iec61850"
	"github.com/otfabric/go-mms"

	"github.com/otfabric/iec61850-explorer/internal/buildinfo"
	"github.com/otfabric/iec61850-explorer/internal/model"
	"github.com/otfabric/iec61850-explorer/internal/readonly"
	"github.com/otfabric/iec61850-explorer/internal/service"
)

// Defaults and limits.
const (
	DefaultMaxSessions = 8
	DefaultTimeout     = 10 * time.Second
	MaxTimeout         = 120 * time.Second
	// DefaultEventBuffer is the number of events kept for replay.
	DefaultEventBuffer = 1024
	// maxLostSessions bounds the lost sessions kept for the user to see.
	maxLostSessions = 16
)

// Options configures an engine.
type Options struct {
	Logger *slog.Logger
	// MaxSessions bounds the open sessions. Zero selects DefaultMaxSessions.
	MaxSessions int
	// AllowTarget, when set, is asked before connecting; an error refuses the
	// target. The daemon restricts targets with it; the desktop GUI does not.
	// It is also asked for the host of a proxy that is not DefaultProxy, and
	// with a proxy that resolves host names itself (socks5h, http) the
	// target must then be an IP address.
	AllowTarget func(ctx context.Context, host string) error
	// AllowAddr, when set, is asked for the address a connection actually
	// goes to, when it is opened: the IED's for a direct connection or a
	// socks5 proxy that resolves locally, and that of a proxy that is not
	// DefaultProxy. It closes the gap between AllowTarget's lookup and the
	// dial (DNS rebinding).
	AllowAddr func(addr netip.Addr) error
	// DefaultProxy is the default proxy the operator chose (the daemon's
	// --proxy or ALL_PROXY): "direct" or a proxy URL. When set it replaces
	// the user's setting, cannot be changed through the Service and is not
	// restricted by AllowTarget or AllowAddr. Empty leaves the default to
	// the user's settings.
	DefaultProxy string
	// EventBuffer overrides DefaultEventBuffer.
	EventBuffer int
	// DataDir, when set, is where the engine keeps its files (profiles). It
	// must exist; the caller checks its ownership and mode. Empty keeps no
	// files.
	DataDir string
	// Commission enables Commission grants (ADR 0004). They also need
	// DataDir, for the audit trail.
	Commission bool
}

// Engine implements service.Service.
type Engine struct {
	opts    Options
	log     *slog.Logger
	started time.Time
	hub     *hub
	store   *profileStore
	ns      *nsRegistry
	audit   *auditLog
	// settings holds the user's default proxy.
	settings *settingsStore

	mu       sync.Mutex
	sessions map[string]*session
	order    []string // session IDs, oldest first
	closed   bool
	// opening counts the live sessions being opened: they hold a place of
	// MaxSessions from the check until they are added or fail.
	opening int

	// wg counts the goroutines the engine starts for its sessions (the
	// association watchers, pollers, grant watchers and report deliveries);
	// Close waits for them. Add is called with e.mu or the session's stateMu
	// held, while the engine or the session is still open.
	wg sync.WaitGroup
}

var _ service.Service = (*Engine)(nil)

// New returns an engine.
func New(opts Options) *Engine {
	if opts.MaxSessions <= 0 {
		opts.MaxSessions = DefaultMaxSessions
	}
	if opts.EventBuffer <= 0 {
		opts.EventBuffer = DefaultEventBuffer
	}
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	e := &Engine{
		opts: opts, log: log, started: time.Now(), hub: newHub(opts.EventBuffer),
		sessions: make(map[string]*session), settings: &settingsStore{},
	}
	if opts.DataDir != "" {
		e.store = &profileStore{path: filepath.Join(opts.DataDir, "profiles.json")}
		e.audit = newAuditLog(filepath.Join(opts.DataDir, "audit"), e.hub, log.Warn)
		e.settings.path = filepath.Join(opts.DataDir, "settings.json")
		if err := e.settings.load(); err != nil {
			log.Warn("the settings were not loaded", "error", err)
		}
	}
	e.ns = newNSRegistry(opts.DataDir, func(format string, args ...any) { log.Warn(fmt.Sprintf(format, args...)) })
	return e
}

// Close closes every session and waits for the goroutines the engine started
// for them, within 5 seconds in all. The engine refuses new sessions
// afterwards. Calling it again does nothing more.
func (e *Engine) Close() {
	e.mu.Lock()
	e.closed = true
	sessions := make([]*session, 0, len(e.sessions))
	for _, s := range e.sessions {
		sessions = append(sessions, s)
	}
	e.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, s := range sessions {
		_ = e.closeSession(ctx, s)
	}
	done := make(chan struct{})
	go func() {
		e.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		e.log.Warn("the engine closed with session goroutines still running")
	}
}

// Health implements service.Service.
func (e *Engine) Health(context.Context) (model.Health, error) {
	return model.Health{
		Status: "ok", Version: buildinfo.Version, APIVersion: model.APIVersion,
		UptimeS:    int64(time.Since(e.started).Seconds()),
		GoIEC61850: buildinfo.ModuleVersion(buildinfo.GoIEC61850Path),
		GoMMS:      buildinfo.ModuleVersion(buildinfo.GoMMSPath),
		Mode:       model.ModeObserve, Time: time.Now().UTC(), Features: e.features(), Quantities: Quantities(), QuantityLabels: QuantityLabels(),
	}, nil
}

func (e *Engine) features() []string {
	f := []string{}
	if e.store != nil {
		f = append(f, model.FeatureProfiles)
	}
	if e.commissionErr() == nil {
		f = append(f, model.FeatureCommission)
	}
	return f
}

// validateTarget fills defaults and checks the target.
func validateTarget(cfg model.TargetConfig) (model.TargetConfig, time.Duration, error) {
	cfg.Host = strings.TrimSpace(cfg.Host)
	if cfg.Host == "" {
		return cfg, 0, service.Errorf(service.CodeInvalidArgument, "the host is empty")
	}
	if strings.ContainsAny(cfg.Host, "/@?# ") || len(cfg.Host) > 253 {
		return cfg, 0, service.Errorf(service.CodeInvalidArgument, "%q is not a host name or address", cfg.Host)
	}
	if cfg.Port == 0 {
		cfg.Port = model.DefaultPort
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return cfg, 0, service.Errorf(service.CodeInvalidArgument, "port %d is out of range", cfg.Port)
	}
	cfg.Proxy = normalProxySetting(cfg.Proxy)
	if _, err := parseProxySetting(cfg.Proxy); err != nil {
		return cfg, 0, service.Errorf(service.CodeInvalidArgument, "proxy: %v", err)
	}
	timeout := DefaultTimeout
	if cfg.TimeoutMS != 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
		if timeout < 100*time.Millisecond || timeout > MaxTimeout {
			return cfg, 0, service.Errorf(service.CodeInvalidArgument, "timeout_ms must be between 100 and %d", MaxTimeout.Milliseconds())
		}
	}
	return cfg, timeout, nil
}

// OpenSession implements service.Service.
func (e *Engine) OpenSession(ctx context.Context, cfg model.TargetConfig) (model.SessionInfo, error) {
	cfg, timeout, err := validateTarget(cfg)
	if err != nil {
		return model.SessionInfo{}, err
	}
	via, err := e.chooseProxy(cfg.Proxy)
	if err != nil {
		return model.SessionInfo{}, err
	}
	if err := e.allowTarget(ctx, cfg.Host, via); err != nil {
		return model.SessionInfo{}, err
	}
	// The place is taken with the check, so that opens at the same time stay
	// within MaxSessions; it is given back on every path that adds no
	// session.
	e.mu.Lock()
	switch {
	case e.closed:
		e.mu.Unlock()
		return model.SessionInfo{}, service.Errorf(service.CodeNotAllowed, "the engine is shutting down")
	case e.openCount()+e.opening >= e.opts.MaxSessions:
		e.mu.Unlock()
		return model.SessionInfo{}, service.Errorf(service.CodeLimitExceeded, "at most %d sessions may be open", e.opts.MaxSessions)
	}
	e.opening++
	e.mu.Unlock()
	reserved := true
	defer func() {
		if reserved {
			e.mu.Lock()
			e.opening--
			e.mu.Unlock()
		}
	}()

	s := &session{
		id: newID(), target: cfg, timeout: timeout, openedAt: time.Now().UTC(),
		rec: &recorder{wire: &wireRing{}}, types: make(map[string]*mms.TypeSpec), state: model.SessionConnected,
		proxy: via,
	}
	s.target.Proxy = redactProxySetting(cfg.Proxy)
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	if err := applyAddressing(cfg.Addressing, &mms.DialOptions{}); err != nil {
		return model.SessionInfo{}, err
	}

	// Connect.
	s.rec.start()
	start := time.Now()
	client, err := e.dial(ctx, s, readonly.AllowedServices(), wireObserve)
	if err != nil {
		detail := classify(err, true)
		e.publishOperation(s.rec, s.id, "connect", addr, start, detail)
		return model.SessionInfo{}, &service.Error{
			Code: service.CodeConnectFailed, Message: fmt.Sprintf("cannot connect to %s: %s", addr, detail.Message),
			Detail: detail, Err: err,
		}
	}
	s.client = client
	if id, err := e.identify(ctx, s); err == nil {
		s.identity = id
	}
	e.publishOperation(s.rec, s.id, "connect", addr, start, nil)

	// Discover.
	s.rec.start()
	start = time.Now()
	tctx, cancel := s.timeoutCtx(ctx)
	tree, err := client.TreeWithOptions(tctx, iec61850.TreeOptions{IncludeFCs: true})
	cancel()
	if err != nil {
		detail := classify(err, false)
		e.publishOperation(s.rec, s.id, "discover", addr, start, detail)
		_ = client.Abort(context.Background())
		return model.SessionInfo{}, &service.Error{
			Code: service.CodeDiscoveryFailed, Message: "the model could not be listed: " + detail.Message,
			Detail: detail, Err: err,
		}
	}
	s.setTree(tree, time.Since(start))
	e.publishOperation(s.rec, s.id, "discover", addr, start, nil)

	e.mu.Lock()
	e.opening--
	reserved = false
	if e.closed {
		e.mu.Unlock()
		_ = client.Abort(context.Background())
		return model.SessionInfo{}, service.Errorf(service.CodeNotAllowed, "the engine is shutting down")
	}
	e.sessions[s.id] = s
	e.order = append(e.order, s.id)
	e.wg.Add(1)
	e.mu.Unlock()

	go func() {
		defer e.wg.Done()
		e.watch(s)
	}()
	info := s.info()
	e.hub.publish(model.Event{Kind: model.EventSession, SessionID: s.id, Session: &info})
	e.log.Info("session opened", "session", s.id, "addr", addr, "proxy", info.Proxy,
		"lds", s.summary.LogicalDevices, "lns", s.summary.LogicalNodes)
	return info, nil
}

// dial opens an association to the session's IED with an allow-list of
// services. Its requests are recorded by the session's recorder.
//
// The association's ISO units are kept for the wire view (wire.go): go-mms
// RawHook is passive, it sees the bytes the client sends and receives.
func (e *Engine) dial(ctx context.Context, s *session, allowed []mms.Service, assoc string) (*iec61850.Client, error) {
	mmsOpts := mms.DialOptions{AllowedServices: allowed, RequestTimeout: s.timeout, Metrics: s.rec, RawHook: s.rec.hook(assoc)}
	if err := applyAddressing(s.target.Addressing, &mmsOpts); err != nil {
		return nil, err
	}
	dctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	c, err := iec61850.Dial(dctx, net.JoinHostPort(s.target.Host, strconv.Itoa(s.target.Port)), iec61850.DialOptions{
		Logger: e.log.With("session", s.id),
		Cache:  iec61850.CacheLazy,
		MMS:    mmsOpts,
		Dialer: e.dialer(s.proxy),
	})
	if err != nil {
		return nil, err
	}
	s.rec.setFlush(assoc, c.MMS().FlushObservations)
	return c, nil
}

// identify asks for the IED's identity. An IED without Identify is normal;
// the request still appears in the connect operation.
func (e *Engine) identify(ctx context.Context, s *session) (*model.Identity, error) {
	tctx, cancel := s.timeoutCtx(ctx)
	defer cancel()
	id, err := s.client.MMS().Identify(tctx)
	if err != nil {
		return nil, err
	}
	return &model.Identity{Vendor: id.Vendor, Model: id.Model, Revision: id.Revision}, nil
}

// watch marks a session lost when its association ends without the user
// closing it.
func (e *Engine) watch(s *session) {
	m := s.client.MMS()
	<-m.Done()
	s.stateMu.Lock()
	if s.closing {
		s.stateMu.Unlock()
		return
	}
	s.state = model.SessionLost
	s.lostErr = classify(m.Err(), false)
	s.stateMu.Unlock()
	e.stopPoller(s)
	e.endGrant(context.Background(), s, model.AuditEnd, "the session was lost")
	info := s.info()
	e.hub.publish(model.Event{Kind: model.EventSession, SessionID: s.id, Session: &info})
	e.log.Warn("session lost", "session", s.id, "error", m.Err())
	e.pruneLost()
}

// pruneLost forgets the oldest lost sessions beyond maxLostSessions.
func (e *Engine) pruneLost() {
	e.mu.Lock()
	defer e.mu.Unlock()
	lost := 0
	for i := len(e.order) - 1; i >= 0; i-- {
		id := e.order[i]
		if e.sessions[id].info().State != model.SessionLost {
			continue
		}
		if lost++; lost > maxLostSessions {
			delete(e.sessions, id)
			e.order = slices.Delete(e.order, i, i+1)
		}
	}
}

// openCount counts the connected sessions. e.mu must be held.
func (e *Engine) openCount() int {
	n := 0
	for _, s := range e.sessions {
		if s.info().State == model.SessionConnected {
			n++
		}
	}
	return n
}

// session returns a session with a model: live, SCL or snapshot. A trace
// session has none and is refused.
func (e *Engine) session(id string) (*session, error) {
	s, err := e.lookup(id)
	if err == nil && s.trace != nil {
		return nil, service.Errorf(service.CodeInvalidArgument, "session %s is a trace session: it has no IED model", id)
	}
	return s, err
}

// lookup returns a session of any kind.
func (e *Engine) lookup(id string) (*session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, ok := e.sessions[id]
	if !ok {
		return nil, service.Errorf(service.CodeNotFound, "no session %q", id)
	}
	return s, nil
}

// CloseSession implements service.Service. Closing a lost session forgets it.
func (e *Engine) CloseSession(ctx context.Context, id string) error {
	s, err := e.lookup(id)
	if err != nil {
		return err
	}
	return e.closeSession(ctx, s)
}

func (e *Engine) closeSession(ctx context.Context, s *session) error {
	// Closing first: from here on the session gets no poller and no grant,
	// so the ones stopped below are the last.
	s.stateMu.Lock()
	wasConnected := s.state == model.SessionConnected
	s.closing, s.state = true, model.SessionClosed
	s.stateMu.Unlock()
	e.stopPoller(s)
	e.endGrant(ctx, s, model.AuditEnd, "the session was closed")

	if wasConnected {
		s.mu.Lock()
		s.rec.start()
		start := time.Now()
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := s.client.Close(cctx)
		cancel()
		if err != nil {
			_ = s.client.Abort(context.Background())
		}
		e.publishOperation(s.rec, s.id, "close", "", start, classify(err, false))
		s.mu.Unlock()
	}

	e.mu.Lock()
	delete(e.sessions, s.id)
	if i := slices.Index(e.order, s.id); i >= 0 {
		e.order = slices.Delete(e.order, i, i+1)
	}
	e.mu.Unlock()
	info := s.info()
	e.hub.publish(model.Event{Kind: model.EventSession, SessionID: s.id, Session: &info})
	return nil
}

// Sessions implements service.Service.
func (e *Engine) Sessions(context.Context) ([]model.SessionInfo, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]model.SessionInfo, 0, len(e.order))
	for _, id := range e.order {
		out = append(out, e.sessions[id].info())
	}
	return out, nil
}

// Browse implements service.Service.
func (e *Engine) Browse(_ context.Context, id, ref string) ([]model.Node, error) {
	s, err := e.session(id)
	if err != nil {
		return nil, err
	}
	key := ""
	if ref = strings.TrimSpace(ref); ref != "" {
		r, err := iec61850.ParseRef(ref)
		if err != nil {
			return nil, service.Errorf(service.CodeInvalidArgument, "%q is not an object reference", ref)
		}
		if r.FC != "" {
			return nil, service.Errorf(service.CodeInvalidArgument, "browse takes a reference without functional constraint")
		}
		key = refKey(r)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.index[key]
	if !ok {
		return nil, service.Errorf(service.CodeNotFound, "%q is not in the discovered model", ref)
	}
	out := make([]model.Node, len(n.Children))
	for i, c := range n.Children {
		out[i] = nodeOf(c)
	}
	return out, nil
}

// Subscribe implements service.Service.
func (e *Engine) Subscribe(ctx context.Context, sinceSeq uint64) (<-chan model.Event, error) {
	return e.hub.subscribe(ctx, sinceSeq), nil
}

// publishOperation ends the recorder's action and publishes it.
func (e *Engine) publishOperation(rec *recorder, sessionID, action, target string, start time.Time, opErr *model.OpError) {
	op := model.Operation{
		Action: action, Target: target, StartedAt: start.UTC(), DurationMS: since(start),
		OK: opErr == nil, Error: opErr,
	}
	op.Wire = rec.commit()
	op.Requests, op.RequestsDropped = rec.stop()
	e.hub.publish(model.Event{Kind: model.EventOperation, SessionID: sessionID, Operation: &op})
}

func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(errors.New("crypto/rand failed"))
	}
	return hex.EncodeToString(b[:])
}
