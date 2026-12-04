# Testing

No hardware: Go tests run against `internal/simied`, a simulated IED that serves `internal/simied/demo.icd` on go-iec61850's server over loopback TCP (with a report control block, a log, two setting groups and a small file store) and counts every MMS service it receives. The frontend tests run against an in-memory mock (`frontend/src/app/service/mock.ts`).

## Tiers

| Tier | Command | What | In CI (`.github/workflows/build.yml`) |
|---|---|---|---|
| Go tests with race | `make test` | Every package; the Wails shell needs its platform's libraries | as `make coverage-pkg-check` |
| Coverage gate | `make coverage-pkg-check` | The `TEST_PKGS` in the Makefile, at least `COVERAGE_MIN` (90 %) in total and `COVER_PKG_MIN` (85 %) per package | yes |
| Frontend | `make frontend-check` | Typecheck and Vitest (adapters, the App against the mock) | yes |
| Fuzz | `make fuzz` (`FUZZTIME`, default 30 s per target) | Every `Fuzz*` target in the `TEST_PKGS` | `fuzz` job in `ci.yml`, 10 s per target; `nightly.yml`, 5 min |
| Build checks | workflow steps | The daemon is static, has no Wails, runs without a display; the image runs; the web bundle is free of the Wails runtime | yes |
| Vulnerabilities | `make vuln` | govulncheck | yes |
| SCL corpus | `make corpus` with `IEC61850_SCL_CORPUS` set to a checkout of the private otfabric/iec61850-scl-corpus | `TestSCLCorpusOffline`: every IED with an MMS server of every corpus file opens offline. The full tree is browsed, then a search, data sets, report control blocks and a snapshot export run, each IED within 5 s; unparsable files are refused | no (the corpus is private) |

`make check` runs fmt, fmt-check, vet, lint, lint-ci, vuln, test, coverage-pkg-check and frontend-check.

## What holds the guarantees

- `TestContract` (`internal/api/contract_test.go`): one suite against the engine and against the engine behind the HTTP API, with the simulated IED: health, failed connect with its classified stage, unknown sessions, open and discover, browse, read (float, boolean, unknown object), close, events. M0's exit criterion.
- `TestWireReadOnly` (`internal/engine`): every workflow against the simulated IED; every service the IED received is in `internal/readonly.Services`.
- `TestGuardRefusesWrite` (`internal/engine`): a write through the engine's own MMS client fails with `mms.ErrServiceNotAllowed` and never reaches the IED.
- `TestNoStateChangingService` (`internal/readonly`): the Observe list contains no state-changing service; adding a read service is a deliberate change of this test.
- `TestSimIEDOnlyInTests` (`internal/readonly`) and `TestNoWailsNoCgo` (`cmd/iec61850-explorerd`): `go list` checks that neither program depends on the simulated IED, and that the daemon links no Wails and nothing that needs cgo.
- `.golangci.yml` (forbidigo) bans state-changing go-iec61850 and go-mms calls and MMS servers outside `_test.go` files, `internal/simied` and the engine's `commission*.go` files.
- `TestConnectRefused`, `TestConnectNotMMS`, `TestClassify` (`internal/engine`): a failed connect names its layer only from the error type.
- `TestSessionLost`: an IED that goes away makes the session `lost`; reads are refused, the tree stays browsable.
- `TestReadBatched` (`internal/engine`): several references go out as one MMS Read per batch of 32; a logical-node read is not batched.
- `TestPollingLifecycle`, `TestPollingOverruns`: polling replaces, counts failures and missed starts, and stops with a lost session.
- `internal/engine/lifecycle_test.go`: the lifecycle contract below (L1 to L16), with concurrent callers through the engine's public methods: one poller after concurrent `StartPolling` and none after `StopPolling`, `MaxSessions` held by concurrent opens, a grant ended only by its own expiry and association, and `Engine.Close` returning after the goroutines of its sessions.
- `TestSCLNodeBound`, `TestSCLTypeDepthRefused`, `TestSCLValuesBound`, `TestSCLTypeOfBound`, `TestOpenSCLCancelled` (`internal/engine`): an access point that expands beyond the node bound or the type depth is refused with `limit_exceeded` (tables one above, at and one below each bound), for the tree, the configured values and the type of a trace member; a cancelled `OpenSCL` opens nothing.
- `TestNamespaceImporterVersion` (`internal/engine`): the binary carries go-iec61850-model v0.10.3 or later, whose NSD import grows in proportion to the package (skipped when the module is not a release, as in a workspace).
- `TestIdleConnectionClosed`, `TestShutdownCutShort`, `TestShutdownUnusedConnection` (`cmd/iec61850-explorerd`): the daemon closes an idle connection after its idle timeout; a stop that has to cut a running request returns an error, so the daemon exits with status 1, and a connection that never sent a request is not counted as cut.
- `TestOpenSCLMatchesDiscovery`: the data model built from the simulated IED's SCL file equals its live discovery, node for node, with the same FCs.
- `TestSnapshotRoundTrip`, `TestExportCSV`: a snapshot reopens with the same tree and answers reads from its values; CSV has one row per leaf value and no spreadsheet formulas.
- `TestDataSetsLiveMatchSCL`, `TestReportsLiveMatchSCL`: the data sets and report control blocks the simulated IED reports are those its SCL defines; the SCL ones claim no IED state.
- `TestFilesJournalsSettingGroups`: file listing and download, log entries in a time range, the setting group control block, and only allowed services on the wire.
- `TestCommissionWriteVerified`, `TestCommissionCapabilities`, `TestCommissionEnds`, `TestCommissionRefused`, `TestAuditAcrossRuns` (`internal/engine`): a grant opens a second association; a write is verified by readback and audited; the Observe association still refuses writes; a grant without `write`, an offline session, an engine without Commission mode or an unwritable audit trail refuse; expiry, close, loss and cleanup end the grant and are audited; the audit sequence continues across runs.
- `TestReportSubscription`, `TestReportSubscriptionRefused`, `TestReportSubscriptionLost`, `TestCreateDeleteDataSet`, `TestDeleteDataSetInUse`, `TestSelectActiveSG` (`internal/engine`): GI and data-change reports named by the data set's members, unbuffered and buffered RCBs, reserve/enable on subscribe and disable/release on unsubscribe and revoke; RCBs another client enabled or reserved are refused; a lost association audits the failed cleanup; data sets are created, read back and deleted, configured ones refused; the active setting group is selected and read back.
- `TestControlModels`, `TestControlNegativeTermination`, `TestControlRefused`, `TestControlInvalid` (`internal/engine`): the sequence of each control model against the simulated IED's GGIO1.SPCSO1 to SPCSO4; XCBR1.Pos ends with a negative termination (blocked by interlocking) while GGIO1.Ind1 is false; a select another connection holds is refused with object-already-selected; one audit record per control. `TestObserveNeverReadsControls` and `TestSBOReadSelects`: Observe mode never reads FC CO.
- `TestControlCheckFlags` (`internal/engine`): the simulated IED checks the interlocking only when asked (an interlock check), and refuses a synchrocheck (blocked by synchrocheck).
- `TestContractM2b3` (`internal/api`): controls through the engine and the HTTP API.
- `TestContractM2b2` (`internal/api`): subscription with its reports as events, data sets and setting groups through the engine and the HTTP API.
- `TestServicesFollowCapabilities` (`internal/commission`): each capability adds only the services it needs; none adds file changes.
- `TestContractCommission` (`internal/api`): grant, write, audit and revoke behave the same through the engine and the HTTP API, and are refused where Commission mode is not offered.
- `TestApplyAddressing`, `TestProfilesStore`, `TestProfileEdges`: ISO addressing is validated before dialling; profiles are stored 0600 and atomically.
- `TestTraceGapsOfSimIED` (`internal/engine`), M4's exit test: a test-only TCP relay (`tracecapture_test.go`) records the Explorer reading the simulated IED, and a test-only writer turns the recording into a classic pcap file (Ethernet, IPv4, TCP with consistent sequence numbers) with the segment that carries a Read response left out. Opened as a trace and linked to a live session of the same IED: the association shows a TCP gap, the `tcp-gap` and `unanswered` findings name their association, frame, time and source, the unanswered Read's objects resolve to `DemoIEDLD0/MMXU1.Hz[MX]` (its data object and data set) and `LLN0.Mod.stVal[ST]`, and a reference the IED does not have is a `not-in-model` finding.
- `TestTraceReportsDecoded` (`internal/engine`): reports captured from a Commission subscription (through the relay) are decoded against the members of the `Events` data set, linked to the SCL file and to the live IED; raw, with the reason, without a link and against a snapshot.
- `TestTraceFixtures`, `TestTraceDamagedAndInvalid`, `TestTraceExports` (`internal/engine`): the captures of `testdata/traces` (see its `NOTICE.md`): statuses, findings, filters and paging, GOOSE and SV, MMS on port 1102 found only when named, a capture captured midstream, `ErrCorrupt` (opens, with a finding) and `ErrFormat` (`invalid_argument`), gzip, the size and session limits; exports with formula-protected cells.
- `TestWireView`, `TestWireRing` (`internal/engine`): an operation's `wire` number returns its units, decoded with go-mms, with the AARQ of the connect and the Read request and response matched by invoke ID; poll cycles keep none; the ring's bounds.
- `TestReportOf`, `TestObjectOf`, `TestGooseModel`, `TestCaptureFindings` (`internal/engine`): a report decoded against its data set and its malformed forms (go-iec61850 `DecodeReport`), the mapping of MMS names, GOOSE control block matching, a finding for every counter, status and issue.
- `TestTraceContract`, `TestTraceHTTP` (`internal/api`): every trace method and the wire view through the engine and the HTTP API.
- `frontend/src/app/Trace.test.tsx`: the trace tab (summary, findings, timeline filter, the correlation picker) and the wire view of the activity panel, against the mock.
- `TestAuthAndHost`, `TestHostCheck`, `TestEventsResume`, `TestEventsEndWhenTokenRotates`, `FuzzRequest` (`internal/api`): token, Host check, SSE replay and resync, rotation.

## Fuzz targets

| Package | Target | Input |
|---|---|---|
| `internal/api` | `FuzzRequest` | Method, path, Host, Authorization and body of a request |
| `internal/daemon` | `FuzzReadToken`, `FuzzReadState` | The token file and the state file |
| | `FuzzListenAddress`, `FuzzTargetAllowList` | The flags `--listen`, `--allow-target` |
| `internal/web` | `FuzzHandlerPath` | A path asked of the web UI |
| `internal/proxy` | `FuzzSOCKSReply`, `FuzzHTTPResponse` | A proxy's answer to SOCKS5 CONNECT and to HTTP CONNECT: accepted only when complete and well formed, the HTTP header within its bound |
| | `FuzzParse` | A proxy URL: its redacted form parses back to the same proxy |
| `internal/engine` | `FuzzOpenSnapshot` | A snapshot file: it opens with each of its nodes in the tree once and exports to a snapshot that opens to the same tree, or is refused as `invalid_argument` or `limit_exceeded`; it allocates at most 64 bytes per byte of input plus 1 MiB |
| | `FuzzOpenSCL` | An SCL file, with the node bound lowered to 4,096: it opens within the bound and browses, or is refused as `invalid_argument`, `limit_exceeded` or `not_found`; it allocates at most 512 bytes per byte of input, 4 KiB per node of the bound and 8 MiB |

go-mms, go-iec61850 and go-mms-trace fuzz their own decoders (go-iec61850: `FuzzDecodeReport`; go-mms-trace: the capture reader and the pipeline). A failing input lands in `testdata/fuzz/<target>/` of its package: commit it with the fix.

## Goroutine leak check

`TestMain` of `internal/engine` and of `internal/api` (`leakcheck_test.go`) records the goroutines before the tests and fails the package when, after every test has ended and cleaned up, a goroutine whose stack holds code of `github.com/otfabric/` is left that was not there before. Goroutines are compared by ID and stack, not counted; one that is ending is waited for, at most 5 seconds. `checkGoroutines` does the same within one test for one function, such as `engine.(*Engine).poll` after `StopPolling`.

## Lifecycle contract (L1 to L16)

The engine is the client side (go-mms associations to IEDs, pollers, grants, report subscriptions); the daemon is the server side (HTTP and server-sent events). The transport below the engine (L4, L7, L8) is go-mms's and is covered by its own tests. Tests named `TestL..` are in `internal/engine/lifecycle_test.go`; each ends with no goroutine of the function it exercises left.

| Row | Covered by | Notes |
|---|---|---|
| L1 Close twice | `TestL01CloseTwice` | the second `CloseSession` is `not_found`; a second `Engine.Close` does nothing more; the engine refuses sessions afterwards |
| L2 Concurrent Close | `TestL02ConcurrentClose` | 8 concurrent `CloseSession` close the association once (one `close` operation); `CloseSession` racing `Engine.Close` |
| L3 Close during a blocked read | `TestL03CloseDuringBlockedRead` | `CloseSession` waits for the read, which ends at its request timeout; the IED's answers are held back by a test relay |
| L4 Close during a write | n/a in the engine (go-mms) | a Commission write and the end of its grant are serialised by the session's lock; not tested separately |
| L5 Close during handshake | `TestL05CloseDuringOpen` | `Engine.Close` while `OpenSession` waits for the IED: the open is refused with `not_allowed` and its association ended |
| L6 Cancel a pending request | `TestL06CancelPendingRead`; `internal/engine/compare_internal_test.go` (a cancelled compare); `TestOpenSCLCancelled`; the daemon cancels its requests when it stops | a cancelled read ends at once, the late answer is dropped, the session reads again |
| L7 Late response | n/a: go-mms | |
| L8 Response after reconnect | n/a: a lost session stays lost, there is no reconnect | |
| L9 Callback calls a public method | n/a: no user callbacks; the `RawHook` recorder only takes its own lock | |
| L10 Callback calls Close | n/a: no user callbacks | |
| L11 Slow callback | `TestHubSlowSubscriber` (`internal/engine/events_test.go`), `TestEventsResume` (`internal/api/stream_test.go`) | a slow event subscriber resyncs, it does not block the engine |
| L12 Queue at capacity | hub replay and resync (`TestEventsResume`) | the report subscription queue (256 reports, `commission_reports.go`) counts what it drops; its overflow count is not tested |
| L13 Concurrent sessions | `TestL13ConcurrentStartPolling`, `TestL13ConcurrentOpenSession`, `TestConcurrentGrantRevoke`, `TestGrantEndsOnlyItself`; the contract suite (sessions one after another) | one poller after concurrent `StartPolling`, no sample after `StopPolling`; at most `MaxSessions` from concurrent opens, a failed open gives its place back; every grant ends once |
| L14 Failure during startup | `TestConnectRefused`, `TestConnectNotMMS`, `TestCommissionRefused` (`internal/engine`); daemon `TestBindRules`, `TestStaleStateFile` | |
| L15 Shutdown(ctx) | `TestCloseWaitsForGoroutines`; the daemon's `start`/`stop` helper (`cmd/iec61850-explorerd/main_test.go`), `TestShutdownCutShort` and `TestShutdownUnusedConnection` | `Engine.Close` waits for its goroutines within 5 s; the daemon waits 5 s for its requests and then exits with status 1 |
| L16 Close racing reconnect | n/a: no reconnect | |

## Callback isolation matrix (C1 to C12)

The callback regression rows C1 to C12 (otfabric/engineering `standards/concurrency.md`, policy 1.8, CONC-R01 and CONC-R02) cover application code: code that a component does not own and runs under its own locks or from its own goroutines. The Explorer has no such boundary of its own. Every package is under `internal/` or `cmd/`, so no other module supplies code to it; it loads no plugin, script or user hook. The code it does not own falls into two groups:

- **Event consumers** (the browser's server-sent event stream in `internal/api/api.go` `events`, the Wails window in `internal/gui/app.go` `ServiceStartup`). They never run on an engine goroutine or under an engine lock: the hub hands each event to a subscriber's bounded channel without blocking (`internal/engine/events.go`, `publish` and `deliver`, 256 events per subscriber), a subscriber that lags misses events and gets a resync, and each consumer reads its channel on a goroutine of its own (the HTTP request's, or the GUI's forwarder). `TestHubSlowSubscriber` and `TestEventsResume` pin this (L11, L12).
- **Callbacks the engine passes into go-iec61850 and go-mms**: the go-mms `Metrics` and `RawHook` of each association (`recorder.ObserveRequest` in `internal/engine/session.go`, `recorder.hook` in `internal/engine/wire.go`), the go-iec61850 report `OnOverflow` (`internal/engine/commission_reports.go`, an atomic counter), the proxy `Dialer` (`internal/proxy`) and the slog logger. These are the libraries' application-code boundaries, not the Explorer's: what the libraries hold when they call them is covered by their own policy 1.8 reviews (otfabric/engineering `audit/reviews/policy-1.8/go-mms.md`, `go-iec61850.md`). The Explorer's side of the contract: each callback returns promptly, takes only the recorder's own leaf mutex (no I/O, no other lock, no call back into the client), and none calls `Close` or `Abort`. Reports reach the user interface through go-iec61850's bounded queue (`QueueSize` 256, drops counted) and the engine's own delivery goroutine (`Engine.deliver`), which publishes to the hub.

| Row | Reason it does not apply |
|---|---|
| C1 A callback blocks indefinitely | n/a: no application code runs on an engine goroutine. A consumer that stops reading blocks only its own goroutine and loses events to a resync (`TestHubSlowSubscriber`) |
| C2 A callback re-enters the API that called it | n/a: no component calls code it does not own and then accepts a call back from it; the event consumers call the `Service` as ordinary clients, with no engine lock held |
| C3 A callback calls another API of the library | n/a: as C2; no engine lock is held while a consumer runs, so there is no lock order to invert |
| C4 A callback calls `Close` | n/a: no callback of the Explorer's; a consumer's `CloseSession` is an ordinary request. `Engine.Close` waits for its own goroutines within 5 s (`TestCloseWaitsForGoroutines`, L15) |
| C5 Every execution reservation is occupied | n/a: no execution reservation for code the Explorer does not own. Its own limits are `MaxSessions`, the report subscriptions per grant and the hub's buffer, each tested (L12, L13) |
| C6 Timeouts repeat under sustained load | n/a: no callback runs under a timeout of the Explorer's; IED requests time out in go-mms (`RequestTimeout`), and a timed-out request leaves no engine goroutine (L6) |
| C7 A result arrives after its deadline, session end or `Close` | n/a: the Explorer applies no result of code it does not own. A late IED answer is go-mms's (L7) |
| C8 An observer or event consumer blocks or fails during a state change | n/a as a callback: events are published after the change is committed, to bounded channels, without blocking; a consumer that stops reading cannot change or delay the engine's state (`TestHubSlowSubscriber`, `TestEventsResume`) |
| C9 A store commits and then fails or stops responding | n/a: no application-supplied store. Profiles, settings and the audit trail are the Explorer's own files |
| C10 A callback panics or calls `runtime.Goexit` during a concurrent mutation | n/a: no code the Explorer does not own runs on its goroutines or under its locks |
| C11 Shutdown while a callback is abandoned | n/a: no callback of the Explorer's to abandon; `Engine.Close` and the daemon's shutdown are bounded at 5 s (L15) |
| C12 No callback is configured | n/a: nothing can be configured from outside the module |

## Coverage policy

`TEST_PKGS` is the engine, the daemon and what they are built from. `cmd/iec61850-explorer` and `internal/gui` are excluded: the Wails shell needs a window. `codecov.yml` ignores `cmd/**`, `internal/gui/**` and `frontend/**`.

## Skips

`go test -short` skips the tests that run `go list`. File-mode tests skip on Windows.

## Large models in the user interface

Measured on 2026-11-09 with the corpus's largest file (an ABB REX640 CID, 2.8 MB: 3 logical devices, 299 logical nodes, 4,502 data objects), daemon and web UI, in a browser:
- **Opening the file:** 82 ms in the daemon.
- **Expanding all logical devices, or searching the whole model:** no main-thread task over 50 ms.
- **Expanding everything at once:** before v0.7.0, expanding all 299 logical nodes and then all 4,502 data objects (about 63,000 DOM nodes) caused one task of 2.2 s. Since v0.7.0 the tree is virtualized: only the rows in view, plus a margin, are in the DOM. With every level expanded (34,465 rows), the page holds about 230 elements, and no main-thread task exceeds 50 ms while expanding. Collapsing or expanding a logical device with 1,349 rows below it takes about 10 ms; jumping to a random scroll position re-renders in about 17 ms.

`frontend/src/app/components/DeviceTree.test.tsx` covers the flattening, the windowing on a 15,001-row tree, the ARIA attributes, and scrolling a row selected through search into view.

Conformance over the corpus (170 IEDs, 2026-11-09, no namespace packages loaded): logical nodes declare IEC 61850-7-4 releases from 2003 to 2007B4, ABB's own namespaces (`REx615:2014`, `REx620:2015`, `1MRS189725`) and others (`IEC 62271-3:2006`); 68 logical devices are Edition 1 (declared, or by the SCL schema). Findings: 338 missing mandatory data objects (errors) and 108 for Edition 1 (warnings), 490 classes and about 25,700 data objects the declared namespace does not define (most of them ABB extension data objects in standard logical nodes, which ABB's namespace package would define), 47 declared namespaces that are not loaded, 503 CDC differences (3,165 more for Edition 1, as information).

The engine handles the whole corpus easily (`make corpus`): 170 IED sessions and about 537,000 nodes. Each IED is also checked for conformance, exported as a point list, and opened a second time and compared with the first, values included (no differences); the slowest session (34,465 nodes) takes about 440 ms with all of that.

## When CI runs

| Event | Workflow | What runs |
|---|---|---|
| Pull request | `pr.yml` | `policy.yml` (otfabric-policy) always; `ci.yml` unless every changed file is documentation; then `OT Fabric Required Checks` |
| Push to a branch | none | nothing; dispatch `ci.yml` to test a branch without a pull request |
| Push to `main` | `policy.yml` | the light checks; the merged commit was tested as the pull request's merge commit |
| Schedule | `nightly.yml` | the scheduled runs, on `main` |
| Release | `release.yml` | the release workflow tests the release commit again |

Documentation means an added or modified `*.md` file outside `.github/`, `testdata/` and `vendor/`, other than `AGENTS.md` and `CLAUDE.md`. A deleted or renamed document, or any other file, runs everything. `OT Fabric Required Checks` fails unless every job that applies succeeded; its summary lists them.
