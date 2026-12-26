# Releases

Release notes, newest first. Each release has a section headed `## vX.Y.Z` with `**Date:**` and `**Previous release:**` lines, ending with a line `---`; the Release workflow publishes that section.

## v0.16.3

**Date:** 2026-12-26
**Previous release:** v0.16.2

Built on go-mms v1.28.2 (was v1.28.1), go-iec61850 v1.39.1 (was v1.38.1) and go-mms-trace v0.5.7 (was v0.5.6), in the application and in the demo set. No change to the Explorer's own code.

### Changed

- **Dependencies.** go-mms v1.28.2 fixes when `Close` of a client returns while a callback blocks. go-iec61850 v1.39 adds the second form of the APDU length of R-GOOSE and R-SV, which the Explorer does not use.


---

## v0.16.2

**Date:** 2026-12-24
**Previous release:** v0.16.1

Built on go-iec61850 v1.38.1 (was v1.38.0) and go-mms-trace v0.5.6 (was v0.5.5), in the application and in the demo set. No change to the Explorer's own code.

### Changed

- **Dependencies.** go-iec61850 v1.38.1 changes which setting group an error names when a server model is built from SCL, which only the demo IEDs do.

---

## v0.16.1

**Date:** 2026-12-22
**Previous release:** v0.16.0

Built on go-mms v1.28.1 (was v1.26.0), go-iec61850 v1.38.0 (was v1.36.0) and go-mms-trace v0.5.5 (was v0.5.4), in the application and in the demo set. No change to the Explorer's own code.

### Changed

- **Dependencies.** The new versions fix GHSA-gv32-c6h7-69c6, GHSA-wm37-c7cq-89w6 and GHSA-xc3p-9vpr-xvc7 (go-mms) and GHSA-g46p-j3mx-gfc3 and GHSA-47cr-rr9r-h75r (go-iec61850). All are in the libraries' MMS servers. The Explorer is an MMS client and runs no MMS server; the demo IEDs do, on 127.0.0.1. The regenerated demo set is unchanged, and a capture decodes to the same.
- The repository moves to otfabric/engineering policy 1.11 (checker v1.11.2).

---

## v0.16.0

**Date:** 2026-12-09
**Previous release:** v0.15.0

Built on go-mms v1.26.0 (was v1.24.0), go-iec61850 v1.36.0 (was v1.34.1) and go-mms-trace v0.5.4 (was v0.4.8), in the application and in the demo set. A minor release: a gzip capture is read to at most 256 MiB after decompression (see Breaking).

### Breaking

- **A capture is analysed to at most 256 MiB after decompression.** Before: the file was at most 256 MiB, and go-mms-trace v0.4.8 read a gzip capture to 16 GiB after decompression. Now: `OpenTrace` passes the Explorer's own limit as `trace.Options.MaxBytes`, so a capture that goes on past 256 MiB after decompression is refused with `limit_exceeded` ("… is larger than 256 MiB after decompression") and no session opens. go-mms-trace v0.5.0 lowered its own default to about 136 MiB; without the option, plain captures from 136 to 256 MiB, which the Explorer accepts, would have been refused. Who notices: users who open a gzip capture that expands past 256 MiB. Migration: open a smaller capture, or one cut into parts.

### Changed

- **Dependencies:** go-mms v1.26.0, go-iec61850 v1.36.0, go-mms-trace v0.5.4 (go-cotp v1.4.4 follows). go-mms v1.25.0 and v1.26.0 change its server (per-source shares, the Authorizer's bound, the wait for a transport's `Close`) and let a client whose association ends on its own close its transport without waiting; go-mms-trace v0.4.9 to v0.5.4 do not change what a capture decodes to. The demo IEDs' share of 32 with an association bound of 1024 is within go-mms v1.25.0's rule.

### Tests

- `TestTraceDamagedAndInvalid`: a plain and a gzip capture past a lowered bound after decompression are refused with `limit_exceeded`, wrapping `trace.ErrLimit`.

### Documentation

- docs/ARCHITECTURE.md (trace sessions), SECURITY.md (the capture bound).

---

## v0.15.0

**Date:** 2026-12-05
**Previous release:** v0.14.9

Built on go-iec61850 v1.34.1 (was v1.33.0) and go-mms v1.24.0 (was v1.23.0), in the application and in the demo set. A minor release: a session whose IED leaves a request unanswered is now lost (see Breaking).

### Breaking

- **A request the IED leaves unanswered ends the session.** A request that times out (the session timeout) still holds its place on the association until the IED answers it. If the IED has not answered it 30 s later, the association now ends (go-mms v1.24.0, through go-iec61850 v1.34.0), and the session becomes `lost` with a timeout error that names the request left unanswered. This includes the report subscription cleanup that go-iec61850 gives up after 5 s when a subscription is closed. A lost session keeps its tree; open a new session to go on. Before, the session stayed connected with the request outstanding, and later requests could wait behind it (docs/ARCHITECTURE.md, Connecting).

### Changed

- go-iec61850 v1.34.0 refuses a negative MMS association, write or handshake timeout, and a negative abandoned-request timeout, before it serves or dials. The explorer and the demo IEDs set none of them, so nothing changes for them.
- go-iec61850 v1.34.1 changes the GOOSE publisher and subscriber; the explorer uses neither (trace analysis is go-mms-trace's, unchanged at v0.4.8), and the demo set builds its GOOSE frames itself.

### Documentation

- docs/ARCHITECTURE.md (Connecting): a request left unanswered ends the session.

---

## v0.14.9

**Date:** 2026-12-05
**Previous release:** v0.14.8

### Security

The go-mms releases between them fix these advisories in the MMS server, which only the demo set's IEDs run (`make demo-ieds`, 127.0.0.1); the explorer itself is an MMS client and does not listen:

- GHSA-933x-v2w2-8wqf (go-mms v1.20.0): application logging and security events held handshake places and association slots that other peers need.
- GHSA-xw5f-m965-5xg8 (go-mms v1.22.0): by default one unauthenticated source could hold every association slot and keep other clients out. The demo IEDs set their own share of 32 (see Changed).

### Changed

- Built on go-iec61850 v1.33.0 (was v1.31.0) and go-mms v1.23.0 (was v1.18.0), in the application and in the demo set (go-iec61850 RELEASE.md v1.32.0 to v1.33.0; go-mms RELEASE.md v1.19.0 to v1.23.0). go-mms-trace stays at v0.4.8, so trace analysis output is unchanged; Observe mode's allow-list (`internal/readonly.Services`) is unchanged.
- Sessions: each `Transport.Send` of an association is bounded (go-mms `DialOptions.SendTimeout`, 5 s); a write that does not complete in time ends the session. A session's `Close` waits for a running report callback at most 5 s.
- **Demo IEDs serve 32 associations from one host.** go-mms v1.22.0 lets one source (an IPv4 address, an IPv6 /64) hold at most 8 associations of a server by default. The demo IEDs listen on 127.0.0.1, so every client of a demo (the explorer's sessions, up to 8 by default, iec61850ctl and other tools) is one source; they set `MaxAssociationsPerSource` to 32. Test: `TestAssociationsFromOneHost`.
- The demo IEDs' log records are written by a log goroutine of the server (go-iec61850 v1.32.0, go-mms v1.20.0); `Close` waits for them at most 5 s.

---

## v0.14.8

**Date:** 2026-12-04
**Previous release:** v0.14.7

### Fixed

- **The wire view keeps the units of an action with that action on go-mms v1.18.0.** go-mms v1.18.0 hands `RawHook` observations to the hook on a goroutine of its own, so the last units of an action (typically the answer) could reach the recorder after the action was committed and were then listed with the next action, or not at all. The recorder now calls the association's `Client.FlushObservations` before it commits an action, bounded at one second; units observed later than that are not kept (docs/ARCHITECTURE.md, wire view). Test: `TestWireCommitFlushes`.

### Changed

- Built on go-iec61850 v1.31.0 (was v1.25.2) and go-mms v1.18.0 (was v1.16.0), in the application and in the demo set (go-iec61850 RELEASE.md v1.26.0 to v1.31.0; go-mms RELEASE.md v1.17.0 and v1.18.0). go-mms-trace stays at v0.4.8, so trace analysis output is unchanged; Observe mode's allow-list (`internal/readonly.Services`) is unchanged.
- Report subscriptions (Commission): go-iec61850 now hands reports to the subscription on go-mms's report delivery goroutine, through a bounded queue (1024 reports), so the reads and writes of the same session are no longer held by report delivery. A subscription's `dropped` still counts the reports lost because the engine's queue was full (`OnOverflow`). Reports lost in go-mms's queue are announced by the library per client (`ReportIndication.ClientLostBefore`), not per subscription; the explorer does not show them.
- MMS log records and `RawHook` observations of a session are delivered on a goroutine of their own (go-mms `ObservationQueue`); under a flood they are dropped and counted by go-mms instead of holding the association (see Fixed for the wire view).
- The simulated IED and the demo IEDs: `ListenAndServe` returns at most 5 seconds after its listener stops (go-mms `ServeJoinTimeout`).

---

## v0.14.7

**Date:** 2026-12-04
**Previous release:** v0.14.6

### Fixed

- **The wire view lists each request before the unit that answers it.** go-mms v1.15.0 and later call the send-side `RawHook` after the write, so the answer to a request (an AARE, a confirmed response or error, a Conclude or Cancel response) can reach the recorder before the request and was then listed first. `Wire` now moves such a request to just before its answer, pairing them by association, PDU kind and, for confirmed and Cancel PDUs, invoke ID; a reused invoke ID pairs with the request that is still open. `seq` and `at` keep the order of capture. Test: `TestWireOrder`.

### Changed

- Built on go-mms v1.16.0 (was v1.14.0), in the application and in the demo set (go-mms RELEASE.md, v1.15.0 and v1.16.0). These releases fix GHSA-ch8g-43r6-prr8 in `iso.Listener`. The explorer is an MMS client and does not listen; only the demo set's IEDs (`make demo-ieds`, 127.0.0.1) do, and they now refuse connections beyond their handshake places at once. On the client side, `Close` and `Abort` of an association are bounded by their context, and the wire view's `RawHook` now runs after the write with its own copy of the unit (see Fixed). go-iec61850 stays at v1.25.2 and go-mms-trace at v0.4.8, so Observe mode and trace analysis output are unchanged.

---

## v0.14.6

**Date:** 2026-11-30
**Previous release:** v0.14.5

No feature is added or changed.

### Changed

- Built on go-iec61850 v1.25.2 (was v1.25.1) and go-mms-trace v0.4.8 (was v0.4.6), in the application and in the demo set (go-iec61850 RELEASE.md, v1.25.2; go-mms-trace RELEASE.md, v0.4.7 and v0.4.8). go-iec61850 v1.25.2 only changes when `rsession.Transport.Stats` counts a frame (`Received` before `Recv` can return it, `Sent` before the write; final values unchanged) and requires go-mms v1.14.0, which the explorer already uses; go-mms-trace v0.4.7 and v0.4.8 have no library code changes. Neither the application nor the demo set uses `rsession` (R-GOOSE/R-SV): the demo's GOOSE and SV scenarios encode Ethernet frames with the `goose` and `sv` packages. So users see no difference in the explorer's behaviour, Observe mode or trace analysis output.

---

## v0.14.5

**Date:** 2026-11-30
**Previous release:** v0.14.4

No feature is added or changed.

### Changed

- Built on go-iec61850 v1.25.1 (was v1.25.0), go-mms v1.14.0 (was v1.13.0) and go-mms-trace v0.4.6 (was v0.4.4), in the application and in the demo set (go-iec61850 RELEASE.md, v1.25.1; go-mms RELEASE.md, v1.14.0; go-mms-trace RELEASE.md, v0.4.5 and v0.4.6). go-iec61850 v1.25.1 and go-mms-trace v0.4.5 and v0.4.6 have no library code changes. go-mms v1.14.0 adds `ServerOptions.LegacyServiceUnknown`, which reports InitializeJournal and GetDomainAttributes under the `Unknown` metrics and log label as before go-mms v1.13.0; it is off by default and neither the simulated IED nor the demo IEDs set it, so their service counts and the explorer's behaviour, Observe mode's allow-list and trace analysis output are unchanged.

---

## v0.14.4

**Date:** 2026-11-30
**Previous release:** v0.14.3

No feature is added or changed.

### Changed

- Built on go-iec61850 v1.25.0 (was v1.24.0), go-mms v1.13.0 (was v1.12.0) and go-mms-trace v0.4.4 (was v0.4.3), in the application and in the demo set (go-iec61850 RELEASE.md, v1.25.0; go-mms RELEASE.md, v1.13.0; go-mms-trace RELEASE.md, v0.4.4). The explorer is an MMS client: the server decision points and security events of these releases do not apply to it, and Observe mode's allow-list (`internal/readonly.Services`) is unchanged. On the client side, when an MMS callback of a session (the wire view's `RawHook`, a report handler) ends its goroutine with `runtime.Goexit`, the association now ends with an error instead of being reported as an orderly close. Trace analysis output is unchanged.
- Tests: InitializeJournal, which go-mms v1.13.0 names as a service of its own (before, `Unknown`), is pinned as never allowed in Observe mode or by a Commission capability.

---

## v0.14.3

**Date:** 2026-11-29
**Previous release:** v0.14.2

No feature is added or changed.

### Changed

- Built on go-iec61850 v1.24.0 (was v1.23.1), go-mms v1.12.0 (was v1.11.1) and go-mms-trace v0.4.3 (was v0.4.2) (go-iec61850 RELEASE.md, v1.24.0; go-mms RELEASE.md, v1.12.0; go-mms-trace RELEASE.md, v0.4.3). Report subscriptions reassemble segmented reports per RptID, so interleaved segmented reports of several report control blocks are no longer lost, and segments that do not form one report are dropped instead of the first segment being shown as the report.

---

## v0.14.2

**Date:** 2026-11-16
**Previous release:** v0.14.1

No feature is added or changed.

### Changed

- Built on go-iec61850 v1.23.1 (was v1.23.0), go-mms v1.11.1 (was v1.11.0) and go-mms-trace v0.4.2 (was v0.4.1) (go-iec61850 RELEASE.md, v1.23.1; go-mms RELEASE.md, v1.11.1; go-mms-trace RELEASE.md, v0.4.2).

---

## v0.14.1

**Date:** 2026-11-15
**Previous release:** v0.14.0

Fixes for concurrent requests (polling, the session limit, Commission grants), bounds on SCL files and on the daemon's idle connections, and the daemon's exit status after a stop that had to cut requests. Moves to go-iec61850-model v0.10.3. No change to the API.

### Fixed

- **Polling.** A `StartPolling` that arrives while another one for the same session is still running (the web UI starts polling again each time a point is pinned or unpinned, and two tabs can do it at once) replaces the session's poller in one step, so one poller remains, and `StopPolling` or closing the session stops it. Before, a poller could be left that kept reading the IED and publishing samples after the session was stopped or closed.
- **Session limit.** `--max-sessions` (the engine's `MaxSessions`) also holds for sessions opened at the same time: an open reserves its place before it connects and gives it back when it fails. Before, opens that started together could all pass the check.
- **Commission grants.** A grant's expiry and the end of its association end that grant only: a grant made after an earlier one was revoked is no longer ended by the earlier grant's timer, and is not audited as expired. The expiry timer is set before the grant is in force.
- **SCL files.** An access point whose data types expand to more than 1,048,576 data objects and attributes, or nest more than 64 type references deep (go-iec61850's `DefaultMaxTypeDepth`), is refused with `limit_exceeded`, naming the IED, the access point and where the expansion stopped. Before, the engine used go-iec61850's `scl.Flatten`, which stops at its own bound (33,554,432 rows, which takes long and much memory to reach) or at the type depth and leaves the rest out without a message; such a file opened in part. Correction to the v0.13.6 notes: an SCL file beyond the expansion limits was not refused on import, it is from this release. The walk for the configured values (compare, point lists) and the types the engine names for a trace link have the same bound. The largest real file measured so far expands to 34,465 nodes (TESTING.md). Opening an SCL file now ends when its request is cancelled.
- **Daemon: idle connections.** The daemon closes an HTTP connection that waits more than 2 minutes for its next request. A running request, such as the event stream, is not affected. Before, a connection was kept open without limit between requests.
- **Daemon: exit status.** When a stop has to cut requests that are still running after 5 seconds, the daemon says so and exits with status 1, so that systemd and scripts record an unclean stop (docs/REMOTE-USE.md). It exited with status 0. A connection a client opened in advance and on which it sent no request is closed without counting as cut.
- **Engine shutdown.** `Engine.Close` waits, within its 5-second bound, for the goroutines it started for its sessions (association watchers, pollers, grant watchers, report delivery) before it returns.

### Changed

- Built on go-iec61850-model v0.10.3 (was v0.10.1), go-cotp v1.4.2 (was v1.4.1) and go-tpkt v1.2.2 (was v1.2.1), go-cotp and go-tpkt also in the demo module (go-iec61850-model RELEASE.md, v0.10.2 and v0.10.3; go-cotp RELEASE.md, v1.4.2; go-tpkt RELEASE.md, v1.2.2). For the application this means:
  - Loading a namespace package takes time and memory in proportion to its size.
  - A namespace package is refused when a document has more than 10,000 findings or the package more than 100,000; when a name, abbreviation or variant, or a namespace's ID, version or revision, holds a control character or a Unicode line or paragraph separator; when a `literalVal` is outside a 32-bit integer; when an XSD schema or a manifest is larger than the document limit, or a manifest has more than 10,000 elements; and when an archive entry declares a compressed size larger than the archive. A package in the data directory that is refused at start is logged and skipped, as any package that does not load.
  - go-cotp and go-tpkt reuse their write buffers; what goes on the wire is unchanged.

### Tests

- The lifecycle matrix L1 to L16 in TESTING.md, with tests for closing twice, concurrent closes, a close during a blocked read and during an open, a cancelled read, concurrent `StartPolling`, concurrent `OpenSession` and concurrent grants and revokes (`internal/engine/lifecycle_test.go`).
- A goroutine leak check in `TestMain` of `internal/engine` and `internal/api`.
- Fuzz targets `FuzzOpenSnapshot` and `FuzzOpenSCL` with invariants and allocation budgets; boundary tables for the SCL bounds; tests of the daemon's idle timeout and of a stop that cuts a request; a test that the binary carries go-iec61850-model v0.10.3 or later.

### Documentation

- SECURITY.md states the SCL bounds and the daemon's connection timeouts, and no longer says that there is no release. docs/ARCHITECTURE.md describes batched reads, the report decoder of go-iec61850 and the current go-mms-trace version; the `api` package comment says which endpoints accept values to write; README.md names the current release.

---

## v0.14.0

**Date:** 2026-11-15
**Previous release:** v0.13.7

Moves to go-mms-trace v0.4.1 (was v0.3.7). Some results of a capture analysis change; the application's own functions do not.

### Changed

- Built on go-mms-trace v0.4.1 (go-mms-trace RELEASE.md, v0.4.0 and v0.4.1). For the application this means:
  - A response is shown as answered only when the capture holds everything both sides sent between the request and the response; otherwise the pairing is marked uncertain.
  - A stream whose start is not in the capture, or that follows a hole, is framed again only at a TPKT header that fits, so one lost packet no longer loses the PDUs after it.
  - A capture is read up to 16 GiB after decompression, with at most 65,536 interfaces and 65,536 sections; past a limit the analysis ends with what it has and says so.

---

## v0.13.7

**Date:** 2026-11-14
**Previous release:** v0.13.6

No change to the application.

### Changed

- Built on go-iec61850 v1.23.0 (was v1.22.0), go-mms v1.11.0 (was v1.10.0) and go-mms-trace v0.3.7 (was v0.3.6) (go-iec61850 RELEASE.md, v1.23.0; go-mms RELEASE.md, v1.11.0). An MMS connection carries TSDUs of up to the MMS PDU size and its framing (65,539 octets at the least); a longer one ends the connection, where up to 4 MiB were taken before. A device that keeps to the negotiated PDU size is not affected. The simulated server of the demo holds at most 1024 associations at once.

---

## v0.13.6

**Date:** 2026-11-14
**Previous release:** v0.13.5

No change to the application.

### Changed

- Built on go-iec61850 v1.22.0 (was v1.20.2), go-mms v1.10.0 (was v1.9.3), go-cotp v1.4.1 (was v1.3.0) and go-tpkt v1.2.1 (was v1.1.0). go-iec61850 v1.21.0 and v1.22.0 add default limits for file reads, SCL documents (size, nesting, type depth, expanded nodes) and journal reads of all pages, and `Tree` returns the context's error when it ends while it builds; go-mms v1.10.0 bounds server writes and peer-defined lists (go-iec61850 and go-mms RELEASE.md). The Explorer reads one journal page per request and already reports a discovery that runs out of time as a timeout, so its errors are unchanged; an SCL file beyond the new limits is refused on import.

---

## v0.13.5

**Date:** 2026-11-14
**Previous release:** v0.13.4

No change to the application.

### Changed

- Built on go-mms v1.9.3 (was v1.9.2), go-iec61850 v1.20.2 (was v1.20.1) and go-mms-trace v0.3.6 (was v0.3.5). go-mms v1.9.3 bounds counts, indexes and REAL exponents when they are decoded (go-mms RELEASE.md, v1.9.3); the go-iec61850 and go-mms-trace library code is unchanged.

---

## v0.13.4

**Date:** 2026-11-14
**Previous release:** v0.13.3

No change to the application.

### Changed

- Built on go-iec61850 v1.20.1 (was v1.19.4) and go-mms-trace v0.3.5 (was v0.3.4). go-iec61850 v1.20.0 added the sender address of R-GOOSE and R-SV frames to the library; the application does not use it yet.
- CI: otfabric/engineering policy 1.6, the shared actions v3.8.0, and one pull request workflow with a single required check.

---

## v0.13.3

**Date:** 2026-11-13
**Previous release:** v0.13.2

### Fixed

- API: a path under `/api/v1` with an encoded slash in its first segment, such as `/api/v1%2f`, got Go's plain-text `404 page not found`; it now gets the API's JSON `not_found` error, as every other unknown endpoint does. Found by the nightly fuzzing of `FuzzRequest`; the input is kept in its corpus.

---

## v0.13.2

**Date:** 2026-11-12
**Previous release:** v0.13.1

No change to the application's behaviour.

### Changed

- go-iec61850 v1.19.4, go-mms v1.9.2 and go-mms-trace v0.3.4 (were v1.19.1, v1.9.1 and v0.3.2), in the application and the demo module.

---

## v0.13.1

**Date:** 2026-11-12
**Previous release:** v0.13.0

### Changed

- **Built on go-mms v1.9.1, go-iec61850 v1.19.1 and go-mms-trace v0.3.2** (were v1.9.0, v1.19.0 and v0.3.0), in the Explorer and its demo; go-iec61850-model stays at v0.10.1. These are fix releases with no API change:
- go-mms and go-iec61850 range-check their integer conversions.
- go-iec61850: closing a server no longer races with a request in flight, which covers the simulated IED and the demo's live IEDs; a Send on a closed session returns `ErrClosed`.
- Traces: go-mms-trace v0.3.2 decodes as v0.3.0 did.
- Demo: the captures regenerate byte-identical, and the counts are unchanged. `demo/README.md` names the new versions.

---

## v0.13.0

**Date:** 2026-11-11
**Previous release:** v0.12.0

### Changed

- **Built on go-mms v1.9.0, go-iec61850 v1.19.0, go-iec61850-model v0.10.1 and go-mms-trace v0.3.0** (were v1.8.0, v1.17.1, v0.9.1 and v0.2.1), in the Explorer and its demo. What changes in the Explorer:
- Controls: the T of Operate, SelectWithValue and Cancel carries the TimeQuality "clock not synchronised" (0x2a; was 0x0a, synchronised), go-iec61850's honest default for a host clock whose synchronisation is unknown. The time is the same host time.
- The simulated IED and the demo's live IEDs apply BufTm (IEC 61850-7-2 §17.2.2.9): changes of different members within BufTm share a report, and reports leave without the fixed 100 ms delay. The times their server stamps carry TimeQuality 0x2a (no `Clock` is set).
- The client enforces the outstanding-request and nesting limits negotiated at Initiate (go-mms v1.9.0).
- The semantic mapping covers the measurement, supervision, process and DER classes of go-iec61850-model v0.10 (was MMXU, MMXN and MMTR).
- Report subscriptions already register the subscription before RptEna is written, as go-iec61850 v1.18 requires for buffered entries sent right after the RptEna response.
- Demo: the captures regenerate byte-identical (the scenario sets its own times and qualities and waits for each report). `demo/README.md` moves BufTm and the host clock to the gaps fixed since the demo was made and names the new versions.

---

## v0.12.0

**Date:** 2026-11-11
**Previous release:** v0.11.3

### Changed

- **Built on go-mms v1.8.0, go-iec61850 v1.17.1, go-iec61850-model v0.9.1 and go-mms-trace v0.2.1** (were v1.7.2, v1.16.2, v0.8.2 and v0.1.4), in the Explorer and its demo. These are the ISO 9506 and IEC 61850 spec-review releases. What changes in the Explorer:
- SCL sessions list each report control block under the names an IED serves it by. A ReportControl is indexed by default (IEC 61850-6 §9.3.8), so `<ReportControl name="urcbMeas">` with `max="2"` becomes `urcbMeas01` and `urcbMeas02`, and `indexed="false"` keeps the name as written. A SCL-to-IED comparison then matches the instances by name. go-iec61850 v1.17 servers, including the simulated IED and the demo's live IEDs, serve indexed instances this way.
- Comparing report control blocks leaves out the OptFlds buffer-overflow and entryID of an unbuffered RCB: an IED reads them back as false whatever was configured (IEC 61850-8-1 Table 63).
- Closing a session ends its associations in order (Conclude, then A-RELEASE) instead of only closing the connection.
- Traces: go-mms-trace v0.2 reports a go-mms v1.8.0 association's close as `release`, a Reject as the `reject` status, and a confirmed-service CHOICE that is not context-specific as a decode error.
- Demo: the captures are regenerated with these versions. Each association now ends in Conclude and release, which adds 2 frames each. Capture 03 carries its 7 position changes in 4 reports, because members that change at the same moment share a report. In capture 08, the server's Reject has no invoke ID, because the request's could not be read (ISO 9506-2 §8.6), and the client ends the read at once: there is no `orphan` any more, and the Explorer lists 27 findings (was 28). `demo/README.md` records the new counts and moves the out-of-order reports and the invoke-ID-0 Reject to the gaps fixed since the demo was made.

---

## v0.11.3

**Date:** 2026-11-10
**Previous release:** v0.11.2

### Changed

- Built on go-iec61850 v1.16.2 (was v1.16.1) and go-mms-trace v0.1.4 (was v0.1.1), in the Explorer and its demo. go-iec61850 v1.16.2 changes only its go-mms requirement, which the Explorer already had at v1.7.2. go-mms-trace v0.1.2 to v0.1.4 change only their dependencies, `mmstracectl` and test data licensing, so trace analysis behaves as before.

---

## v0.11.2

**Date:** 2026-11-10
**Previous release:** v0.11.1

### Changed

- **Built on go-mms v1.7.2** (was v1.7.1), in the Explorer and its demo. A TimeOfDay (BinaryTime) whose millisecond field is one day or more now decodes instead of failing the whole PDU: ISO 9506-2:2003 §7.5.1 only requires bits 28–31 to be zero, so a 4-octet value keeps the field as is (up to 2^28−1 ms, a deadline past midnight) and a 6-octet value carries it into the following days. A field with bits 28–31 set is rejected (otfabric/go-mms#30). Captures and live reads with such a value now show it instead of a decode error.

### Documentation

- **Playbooks** ([docs/PLAYBOOKS.md](docs/PLAYBOOKS.md)): eight task-oriented scenarios with screenshots on the demo substation: inspect an SCL file and search by quantity, check conformance (Edition 1, vendor namespaces), commission a live IED, verify it against its SCL, operate a breaker in Commission mode, analyse a station capture, find what went wrong in a capture, export a point list.
- **Demo video and screenshots** in the README: a demo of three and a half minutes with subtitles (`docs/media/demo.mp4`, burnt-in captions and a soft subtitle track, `docs/media/demo.vtt`), a highlight GIF and screenshots of every view. `docs/media/record-demo.mjs` makes them with Playwright and ffmpeg against the daemon and `make demo-ieds`.

### Fixed

- **Commission dialog**: it no longer says that controls are not offered; they have been since v0.5.0.
- **Captured values are named by the linked model.** The structures of captured reports (and the values of the reads and writes in the timeline) showed their components without names (`{10 components}`, rows named `·`). A trace linked to an SCL session names them from its data type templates, linked to a live session from the IED's variable types (read in Observe mode when linking): `PTOC1.Str[ST]` shows `general`, `dirGeneral`, `phsA`, ..., `q` as a quality and `t` as a time stamp. Only a value with exactly the type's shape is named; otherwise it stays unnamed, as does a data object whose SCL type mixes attributes and sub-data objects under one FC (the order is not known).
- **Positions by name.** A control's outcome shows a double point position (Dbpos) as `on`, `off`, `intermediate-state` or `bad-state` (the bits in the tooltip), and the audit trail records and shows the stVal before and after a control, `on (10)` → `off (01)`.
- **Quantities in words.** The quantity list of the search shows "Active power", not `active-power`; the identifier is still what is searched. API: `GET /api/v1/health` gives `quantity_labels` (go-iec61850-model `Quantity.Label`).
- **The session bar keeps one line** at 1280 and 1024 px: the information truncates, and below 1536 px the buttons show their icon, with the label as the tooltip and accessible name. The Disconnect button no longer wraps onto a second line.
- **More room for traces.** The bottom dock takes a fifth of the height in a trace session (a third elsewhere) and can be collapsed to its tabs (remembered per browser); a tab opens it again.

---

## v0.11.1

**Date:** 2026-11-10
**Previous release:** v0.11.0

### Fixed

- **SCL files of ABB's tools keep their addresses** (go-iec61850 v1.16.1): `<P type="IP" xsi:type="tP_IP">` was read with the type `tP_IP`, so such files opened without IP addresses, OSI selectors and GOOSE and SV MAC addresses. Optional booleans that the file leaves out take their schema default: an absent TrgOps `gi`, OptFields `bufOvfl`, SMV `multicast` or ConfDataSet `modify` read false, and an Edition 1 report control block never allowed GI.

### Changed

- **Demo set: every quantity of the search by quantity.** Every MMXU carries all its measurements (voltages line to line, line to neutral and line to ground, per-phase powers, power factor, impedance), the feeders and the transformer have energy meters (MMTR), the transformer an MMXN for the tap changer's motor supply and an MHAI; the search finds points for all eleven quantities. The SCL files write addresses in ABB's attribute order and `bufOvfl` explicitly; SCD and CIDs compare without differences, Edition 1 feeder included.

### Dependencies

go-iec61850 v1.16.1.

---

## v0.11.0

**Date:** 2026-11-10
**Previous release:** v0.10.1

### Added

- **A demo set** (`demo/`, its own Go module): AA1 Northfield, a 110/20 kV substation of five IEDs (two feeders, one of them Edition 1, a transformer with a tap changer and a made-up vendor namespace, busbar protection with breaker failure, a 9-2LE merging unit) and an HMI. An SCD, a CID per IED and the vendor's NSD; eight pcapng captures of real traffic between go-iec61850 clients and servers built from those CIDs, with GOOSE and Sampled Values from go-iec61850's encoders: browse and poll, reports, SBO controls with an interlock refusal, settings, files and logs, GOOSE trip and breaker failure, SV around a fault, the whole fault across MMS, GOOSE and SV, and a capture of problems for the findings. `make demo-ieds` serves the IEDs live from their CIDs on 127.0.0.1:10201-10205. `demo/README.md` describes each file and a demo script. `make demo` regenerates the set byte for byte; `make demo-check` (also in CI) checks that and analyses every capture with go-mms-trace.

### Changed

- **Start view.** Connect to an IED, Open without an IED and Analyse a capture are side by side, each saying what it offers; proxy, ISO addressing, profile and the default proxy are under their options. The watch and activity dock appears once a session, a watched point or activity exists.

### Fixed

- **macOS: the desktop application is linked for macOS 13.0**, the minimum its webview code and `Info.plist` declare. It was linked for 11.0, Go's default, with a linker warning for every object file (`make build-gui`, `make bundle-macos`).

---

## v0.10.1

**Date:** 2026-11-10
**Previous release:** v0.10.0

### Changed

- **Captured reports are decoded by go-iec61850.** The fields of a report in a capture (RptID, OptFlds, the optional fields, inclusion, data references, values, reasons) are decoded by go-iec61850 `DecodeReport` (v1.16.0), which is strict about the IEC 61850-8-1 report format. v0.10.0 walked them in the engine because go-iec61850's decoder was not exported. A report that does not follow the format is still shown with its values as captured, and the reason. The engine no longer decodes any protocol itself.

### Dependencies

go-iec61850 v1.16.0 (new: `DecodeReport`), go-mms-trace v0.1.1, go-mms v1.7.1.

---

## v0.10.0

**Date:** 2026-11-10
**Previous release:** v0.9.0

### Added

- **Trace analysis (M4).** Open a capture (pcap or pcapng, plain or gzip, at most 256 MiB) from the connection screen: it opens as a trace session in its own tab, analysed offline by [go-mms-trace](https://github.com/otfabric/go-mms-trace) v0.1.1. MMS ports default to 102 and can be set (1102 for iec61850-interop captures). A damaged capture opens with what was read before the damage; a file that is not a capture is refused. At most 4 trace sessions are open at once. API: `POST /api/v1/traces/open?name=&ports=`.
- **Summary, associations, timeline, reports, streams.** The summary shows the file (format, packets, time span, SHA-256, link types), counts by status and service and the analyser's counters. Associations show their endpoints, TSAPs, AARE result, authentication mechanism (never a credential), Initiate parameters, how they opened and closed, and TCP gaps. The timeline lists the confirmed services with time, association, invoke ID, service, status (ok, error, reject, unanswered, orphan, pending), latency, the objects they name and the error, with filters (association, service, status, time window) and paging; a row opens the decoded request and response. Reports, GOOSE streams (with their issues) and Sampled Values streams (lost, repeated samples) have their own views. API: `GET .../trace/summary`, `.../trace/associations`, `.../trace/streams`; `POST .../trace/timeline`, `.../trace/reports`.
- **Findings: the gaps of a capture.** TCP gaps, associations captured midstream, rejected, aborted, reset or still open at the end, unanswered, rejected, failed, orphan and pending transactions, PDUs that did not decode, TPKT resyncs, COTP and TSDU errors, unsupported packets, a truncated or damaged file, GOOSE sequence issues and lost or repeated SV samples; each with a severity, where it is (association, frame, time, transaction or stream) and the go-mms-trace field it comes from. API: `POST .../trace/findings`.
- **Correlation with a model.** Link a trace to an IED, SCL or snapshot session: MMS names become IEC 61850 references (`LLN0$ST$Mod$stVal` in domain `LD` is `LD/LLN0.Mod.stVal[ST]`) and are looked up in that model, with the data object, data sets and control blocks they concern; what the model does not have is a "not in the model" finding. Captured IEC 61850 reports are matched to their report control block by RptID and decoded against the data set's members (inclusion bit string, data references, reasons) when the linked session defines them; otherwise they are shown as captured, with the reason. GOOSE streams are matched to the model's GOOSE control blocks, or the view says the model has none. A live session's definitions are read in Observe mode when it is linked. API: `PUT .../trace/link`.
- **Exports.** Findings and the timeline as CSV (cells protected against spreadsheet formulas) or JSON (`otfabric.iec61850-explorer.trace/1`). API: export formats `findings-csv`, `findings-json`, `timeline-csv`, `timeline-json`.
- **Wire view.** In the activity panel, an operation of a live session shows the MMS units it sent and received: direction, association (Observe or Commission), session, presentation and ACSE kinds, the decoded PDU and the bytes as hex (first 4 KiB), with the units of its requests marked by invoke ID. The engine keeps the units of the newest operations (256 units, 4 MiB per session) and never logs them. API: `GET /api/v1/sessions/{id}/wire?operation=`; operations carry `wire`.

### Changed

- API version 0.5: sessions carry `kind` (`live`, `scl`, `snapshot`, `trace`) and, for a trace, `trace`. The model views refuse a trace session (`invalid_argument`).

### Dependencies

go-mms-trace v0.1.1 (new), go-iec61850 v1.15.2, go-mms v1.7.1 (`DecodeTSDU`, used for the wire view), go-iec61850-model v0.8.2, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.9.0

**Date:** 2026-11-10
**Previous release:** v0.8.0

### Added

- **Connecting through a proxy.** An IED can be reached through a SOCKS5 proxy (`socks5://`, the Explorer resolves the IED's name; `socks5h://`, the proxy resolves it) or an HTTP proxy's CONNECT method (`http://`), each with an optional `user:password@`. The connection form and profiles have a Proxy field: empty uses the default proxy, `direct` connects without one. The default proxy is a setting below the connection form, kept in the data directory (`settings.json`, mode 0600). A session shows the proxy it connected through with the password replaced; the password never appears in sessions, events, logs, errors or snapshots. A failure through a proxy is reported at the stage `proxy`, with the SOCKS reply code or HTTP status when the proxy refused. API: `proxy` in `POST /api/v1/sessions` and in profiles; `GET`, `PUT /api/v1/settings`.
- **Daemon: `--proxy`.** `iec61850-explorerd --proxy URL` (or `--proxy direct`) sets the default proxy; without the flag, `ALL_PROXY` or `all_proxy` does. The daemon logs the proxy in use at start, without its password. A default the operator sets cannot be changed through the API; the web UI shows it read-only.

### Changed

- **Daemon: the target allow-list is checked when connecting.** Besides the check of the host name when a session is opened, the address actually connected to is checked when the TCP connection is opened, so a name that resolves elsewhere in between (DNS rebinding) is refused.
- **Daemon: the allow-list applies to proxies.** A proxy a user of the daemon names must itself be inside the allow-list; the operator's `--proxy` is trusted. With `socks5h://` and `http://`, which resolve the IED's name at the proxy, the IED must be given as an IP address.

### Dependencies

go-iec61850 v1.15.2 (new: `DialOptions.Dialer`, the hook the proxy uses), go-mms v1.7.1 (new: `Close` bounded by its context; a GetVariableAccessAttributes response whose optional address is encoded primitive, as some IEDs send it, is accepted), go-iec61850-model v0.8.2, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.8.0

**Date:** 2026-11-09
**Previous release:** v0.7.0

### Added

- **Namespace view (M3c).** The node panel shows what the IEC 61850 namespace defines for the selected node: its logical node class and base class, the data object's CDC and presence, the attribute's type and FC, and for a measurement the quantity, phase and unit. For a logical node it lists the class's data objects, which the node has, and which mandatory ones are missing. From go-iec61850-model's embedded namespaces (every release IEC publishes); identifiers and structure only, no documentation texts unless a loaded package brings them. API: `GET /api/v1/sessions/{id}/semantics?ref=`.
- **Conformance check (M3c).** Check, in the session bar, lists missing mandatory data objects (error), logical node classes the namespace does not define (warning), data objects a class does not define (information), and, for an SCL file, data objects whose CDC differs from the namespace's (warning). API: `GET /api/v1/sessions/{id}/conformance`.
- **Checked against what the device declares.** Each logical node is checked against the namespace its logical device declares (`LLN0.NamPlt.ldNs`) or it declares itself (`lnNs`), and an extension data object against its `dataNs`; the check shows what was declared and checked against. A device of IEC 61850-7-4 Edition 1 (declared as 2003, or an SCL file of schema 1.7 without a declaration), for which IEC publishes no namespace definitions, is checked against Edition 2, and a mandatory data object it lacks is a warning ("since Edition 2"). A declared namespace that is neither built in nor loaded is reported.
- **Namespace packages, vendor extensions.** Load NSD packages (a ZIP archive or one NSD document) in the Check view: official releases not built in, or a vendor's extension namespaces, so that logical nodes and data objects declared in them are checked against their definitions. An extension data object a vendor adds to a standard logical node without its own `dataNs` is found in the vendor namespace the device declares elsewhere. Their documentation texts, when the package has them, show in the Namespace view (never in exports). Packages are kept in the data directory. API: `GET`, `POST /api/v1/namespaces`, `DELETE /api/v1/namespaces/{id}`.
- **Search by quantity (M3c).** The search can ask for a measured quantity (frequency, voltage, current, power, ...): it finds the data objects that measure it by the namespace's semantic rules. The engine lists the quantities in its health (`quantities`).
- **Point lists (M3d).** Points CSV and Points JSON export every attribute of the open tab with its FC, the namespace's CDC, type and presence, the quantity and unit, and the data sets and report control blocks that carry it, for SCADA and gateway engineering. API: `points-csv` and `points-json` export formats.
- **Compare values (M3b).** The Compare view has a Values option: it adds the values of configuration, description, set point and setting attributes (FC CF, DC, SP, SG) to the comparison. An SCL file gives its configured values (instance values, or the type's defaults), an IED the values read now, a snapshot the values it holds. Enumerations compare by ordinal and show the SCL literal; floats compare at FLOAT32 precision. Settings compare per setting group between two SCL files, and in the IED's active group against an IED. API: `values` in `POST /api/v1/compare`.

### Dependencies

go-iec61850 v1.14.0, go-iec61850-model v0.8.2 (new: every published NSD release, embedded compressed), go-mms v1.5.0, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.7.0

**Date:** 2026-11-09
**Previous release:** v0.6.1

### Added

- **Compare (M3a).** Any two open sessions can be compared: an SCL file with the IED, a snapshot with the IED, two IEDs, two SCL files. The comparison covers the model (logical devices, logical nodes, data objects and attributes, their functional constraints and LN classes), the data sets (members, in order) and the report control blocks (buffered, report ID, data set, configuration revision, optional fields, trigger options, buffer time, integrity period). An SCL report control block is matched to the indexed instances the IED serves. Every difference shows the reference and both values; a missing node is listed once, not with everything below it. The comparison only reads: in Observe mode it lists the data sets and report control blocks of a live session from the IED. API: `POST /api/v1/compare`.

### Changed

- The device tree is virtualized: only the rows in view are rendered. Expanding a large model completely (34,465 rows for a 2.8 MB vendor CID) no longer blocks the user interface; before, expanding all data objects of that file took one task of 2.2 s.
- A node picked in the search results is scrolled into view in the tree.
- Tree rows carry `aria-level`, `aria-setsize` and `aria-posinset` (the flat form of the ARIA tree pattern).

### Dependencies

go-iec61850 v1.12.1, go-mms v1.5.0, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.6.1

**Date:** 2026-11-09
**Previous release:** v0.6.0

### Changed

- Built on go-iec61850 v1.12.1. More SCL files open as offline sessions:
  - files that declare a schema version the library has no bindings for (2007A, 2007B5, a non-2007 version) open with a `schema-fallback` warning;
  - files declared as `encoding="utf8"` open.

  The SCL check also reports missing required attributes, a missing `Header` element, and file-kind content (an ICD, IID or CID without an IED).

### Dependencies

go-iec61850 v1.12.1, go-mms v1.5.0, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.6.0

**Date:** 2026-11-09
**Previous release:** v0.5.0

### Added

- **Interlock check and synchrocheck** on controls: the Control form asks the IED to check the interlocking and the synchronism before it executes (the Check attribute), and the confirmation, the result and the audit record show which checks were asked for. API: `interlock_check` and `synchro_check` in `POST /api/v1/sessions/{id}/control`.

### Changed

- Built on go-iec61850 v1.10.1, which sends the two Check bits in the standard order (v1.10.0 swapped them).
- The simulated test IED checks the interlocking of XCBR1.Pos only when an interlock check is asked for, and its single point controls refuse a synchrocheck.

### Dependencies

go-iec61850 v1.10.1, go-mms v1.5.0, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.5.0

**Date:** 2026-11-09
**Previous release:** v0.4.0

Commission mode, third step: controls. This release also carries the Observe-mode fix prepared as v0.4.1, which was not released on its own.

### Fixed

- **Observe mode could select a control.** Reading a control's `SBO` attribute is the select of a control with normal security (IEC 61850-8-1), so in v0.4.0 and earlier a read of `…SBO[CO]` (or of a data object or logical node with FC CO) could select a control on the IED. The Read service is in Observe mode's allow-list, so go-mms let it pass. The engine now refuses every read of the functional constraint CO, and reading a data set with a CO member; the node panel offers no read or watch for CO.

### Added

- **Controls** (capability `controls`): operate a controllable data object from its CO section in the node panel, after a confirmation, optionally as a test. The Explorer reads the object's ctlModel and runs its sequence:
  - direct: operate;
  - select before operate: select, then operate;
  - enhanced security: the operate is followed by a wait for the CommandTermination.

  The result shows each step, the IED's reason when it refuses or ends a control negatively (such as object-not-selected or blocked-by-interlocking), and the status before and after. A failed operate after a select is cancelled. Each control is one audit record with all its steps.
- API: `POST /api/v1/sessions/{id}/control`; API version 0.4.

### Changed

- Built on go-iec61850 v1.10.0. Its IED server now reports a data set member that is a whole data object (such as `MMXU1.Hz[MX]`) as the structure of its attributes and reports changes below it; before, the member was sent as `false`. This affects only go-iec61850-based IEDs, such as its example server and the Explorer's simulated test IED.
- The simulated test IED has controls: GGIO1.SPCSO1 to SPCSO4 (one per control model) and XCBR1.Pos (SBO with enhanced security, interlocked by GGIO1.Ind1), and its `Events` data set has a data-object member again.

### Known limitations

- Interlock and synchrocheck flags are not offered yet: go-iec61850 v1.10.0 encodes them in the opposite bit order to libiec61850.
- No time-activated operate.

### Dependencies

go-iec61850 v1.10.0, go-mms v1.5.0, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---

## v0.4.0

**Date:** 2026-11-09
**Previous release:** v0.3.0

Commission mode, second step: reports, data sets and setting groups.

### Added

- **Report subscription** (capability `reports`): subscribe to an unbuffered or buffered report control block, with a general interrogation if wanted. The Explorer reserves and enables the control block; unsubscribing, revoking the grant or ending the session disables and releases it. A control block that another client enabled or reserved is left alone. Reports appear in the new Reports tab with their sequence number, reasons and values, named by the data set's members.
- **Data sets** (capability `datasets`): create a data set in LLN0 from FC-qualified references (the watched points can be used), delete the ones the IED marks deletable.
- **Setting groups** (capability `setting-groups`): switch the active setting group; the control block is read back.
- Every subscription, general interrogation, data set change and setting group switch is in the audit trail, with the step that failed if one did.
- API: `POST`/`DELETE /api/v1/sessions/{id}/reports/subscriptions[/{sub}]`, `POST .../{sub}/gi`, `POST`/`DELETE /api/v1/sessions/{id}/datasets`, `PUT /api/v1/sessions/{id}/setting-groups/active`, the `report` event; API version 0.3.

### Known limitations

- Editing setting values (setting groups' SE values) and controls are not offered yet.
- go-iec61850's own IED server sends data set members that are whole data objects (such as `MMXU1.Hz[MX]`) as `false` in reports and does not report changes below them; members that are attributes work. Real IEDs are not affected by this server gap.

---

## v0.3.0

**Date:** 2026-11-09
**Previous release:** v0.2.0

Commission mode, first step: an IED can be changed, on purpose, with a record of every change.

### Added

- **Commission mode** per session: a grant with a reason, a duration (default 30 minutes, at most 8 hours) and capabilities. It opens a second MMS association whose allow-list holds only the services the capabilities need; the session's own association stays read-only. The grant ends on revoke, at expiry, and when the session or the application ends.
- **Writes** of data attributes with FC SP, CF, DC, SV or BL, with the value as text in the form a read shows it. Each write reads the value before and after and says whether the IED stored what was written.
- **Audit trail**: every grant, end and write with the target, reference, value before, value written and value read back, in `audit/audit-YYYY-MM-DD.jsonl` of the data directory (mode 0600) and in the new Audit tab.
- Daemon flag `--allow-commission`; without it the daemon offers no Commission mode.
- API: `PUT`/`DELETE /api/v1/sessions/{id}/commission`, `POST /api/v1/sessions/{id}/write`, `GET /api/v1/audit`, the `audit` event; API version 0.2.

### Changed

- The header shows the mode of the open session (observe or commission).

### Known limitations

- Report subscription, data set and setting group changes and controls are not offered yet.
- A grant needs a second association: an IED that accepts only one client refuses it.

---

## v0.2.0

**Date:** 2026-11-08
**Previous release:** v0.1.0

Inspection: everything a logical device defines can be seen, still without changing the IED.

### Added

- **Data sets** of a logical device with their members (FC-qualified references and MMS names); read a data set with one request, or pin all its members to the watch table.
- **Report control blocks** with their configuration: RptID, DatSet, ConfRev, TrgOps, OptFlds, BufTm, IntgPd, and from the IED RptEna, Resv or ResvTms, SqNum, GI, Owner, EntryID. An enabled one is marked as possibly owned by another client.
- **Logs** (journals): entries in the last hour, day or week.
- **Setting groups**: the setting group control block (number of groups, active and edit group).
- **Files** of the IED: list and download, at most 64 MiB (desktop: native Save dialog; browser: a download).
- From an **SCL file**, data sets and report control blocks as the file defines them, marked as such and without IED-only state.

### Changed

- Observe mode now allows the read services FileDirectory, FileOpen, FileRead, FileClose and ReadJournal. FileOpen and FileClose open and release a read state for one download; FileRename, FileDelete and ObtainFile stay refused.

### Known limitations

- No Commission mode yet (M2b): no report subscription, writes, controls or setting group changes.

---

## v0.1.0

**Date:** 2026-11-08
**Previous release:** none (first release)

The first release: a read-only IEC 61850 browser, as a desktop application (Windows, macOS, Linux) and as a daemon for gateways with a web UI (Linux amd64, arm64, armv7; container image).

### Added

- **Connect** to an IED over MMS with configurable ISO addressing (T/S/P selectors, AP-titles, AE-qualifiers; omitted with `-`), ask its identity and discover its model.
- **Browse** the model in a tree, **search** it by reference, LN class, FC and kind.
- **Read** values in batches (32 references per MMS Read); structures with their component names, decoded quality and time quality, the MMS domain and item ID of every value, the equivalent `iec61850ctl` command.
- **Watch and poll** points from several IEDs in one table (0.5 s to 1 min), polled by the engine; missed cycles are counted, not caught up.
- **SCL import**: list the IEDs and access points of an SCD/CID/ICD/IID file with their addresses and the parser's findings; browse a data model offline, or connect with the address the file gives.
- **Snapshots** (`otfabric.iec61850-explorer.snapshot/1`): the model and the watched values as JSON; open a snapshot again as an offline session. **CSV** export of the watched values.
- **Connection profiles**, stored by the engine (desktop: the user's configuration directory; daemon: `--data-dir`).
- **Diagnostics**: every action with the MMS requests it caused; a failed connect names its layer (TCP, COTP, session, presentation, ACSE, MMS Initiate) when the error type proves it, with what to check.
- **Observe mode**, enforced in the MMS client (go-mms `DialOptions.AllowedServices`), by the linter and by a wire test: no state-changing service can be sent.
- **Daemon**: bearer token (0600, rotatable), Host check, loopback bind, target allow-list (private and link-local ranges by default), `url` and `token rotate` commands, systemd unit, container image.

### Known limitations

- Control blocks (reports, logs, GOOSE, setting groups) are not built from SCL; the live tree shows them.
- No datasets, reports, controls, setting groups, files or journals yet (M2); no SCL-to-live comparison (M3).
- Releases are not code-signed: macOS Gatekeeper and Windows SmartScreen warn before the first start.

### Dependencies

go-iec61850 v1.9.3, go-mms v1.5.0, go-cotp v1.3.0, Wails v3.0.0-beta.29.

---
