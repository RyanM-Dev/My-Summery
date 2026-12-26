# Go concurrency reference refactoring sprints · 2026

**Goal.** A developer opening either an existing source note or the new handbook should find guidance they can apply on Go 1.27. Start each sprint by auditing the existing references and examples in its scope. Keep explanations that hold up, correct stale claims where they appear, and move the full modern explanation into its numbered handbook note. The Linux Handbook supplies the layout. The [Go specification](https://go.dev/ref/spec), [release notes](https://go.dev/doc/go1.27) and package contracts establish behavior. Use [Anton’s Go 1.26 course](https://antonz.org/go-concurrency/#audience-and-approach) to compare design choices and exercise failure cases.

## What each sprint must modernize

| Sprint | Existing references to audit | 2026 decision to publish and verify |
|---|---|---|
| 1 | Goroutine, especially the loop-capture examples and joining advice | Correct the language-version boundary in the original note. Recommend a joining pattern for new code, explain when the existing Add/Done pattern still fits, and show how the choice changes when callers need an error. [Loop semantics](https://go.dev/blog/loopvar-preview) · [WaitGroup.Go](https://pkg.go.dev/sync#WaitGroup.Go) · [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) |
| 2 | Atomicity, Race Condition, Parallelism & Concurrency, Confinement, Sync and the Goroutine locking examples | Choose single ownership, a mutex around a multi-step invariant, or a typed atomic for an independent counter. Explain which accesses synchronize. Replace the connection-cache recommendation at its source and show why disposable scratch buffers fit Pool. [Memory model](https://go.dev/ref/mem) · [Typed atomics](https://pkg.go.dev/sync/atomic) · [Pool contract](https://pkg.go.dev/sync#Pool) |
| 3 | Channel and For Select Loop, including timeout examples elsewhere in the merged material | Remove obsolete timer-drain recipes from current examples. Explain the Go 1.23 transition and the removal of the compatibility switch in 1.27. Choose a timer lifetime based on whether activity extends the deadline. Use virtual time to test the choice. [Timer semantics](https://go.dev/wiki/Go123Timer) · [Go 1.27 runtime](https://go.dev/doc/go1.27#runtime) · [testing/synctest](https://pkg.go.dev/testing/synctest) |
| 4 | Preventing Goroutine Leaks and Pipelines | Keep a local done channel where one owner broadcasts shutdown. Show a short 🤖 comparison with caller-supplied context for request-scoped work, including how cancellation reaches a blocked stage and how the caller waits for exit. Use typed stages and correct any buffer description that disagrees with the code. [Go pipelines](https://go.dev/blog/pipelines) · [context](https://pkg.go.dev/context) · [Anton’s pipelines](https://antonz.org/go-concurrency/pipelines/) |
| 5 | Fan Out,Fan In, including the prime-finder example | Fix the original merge worker’s blocked receive. Replace the blanket CPU-count rule with a measured worker budget. For CPU-bound work, compare against effective GOMAXPROCS. For I/O, justify a limit from the downstream capacity. Label the book’s timing as historical or replace it with a reproducible measurement. [Container-aware parallelism](https://go.dev/blog/container-aware-gomaxprocs) · [Anton’s pipelines](https://antonz.org/go-concurrency/pipelines/) |
| 6 | All references above and overlapping sections of the Learning Go concurrency guide | Reconcile conflicting guidance across files. Use the race detector for exercised paths and explicit joins for worker completion. Explain where the Go 1.27 goroutineleak profile can help and which reachable blocked goroutines it can miss. [Race detector](https://go.dev/doc/articles/race_detector) · [Go 1.27 leak profile](https://go.dev/doc/go1.27#runtime) |

**Completion rule for each sprint.** In its completion record, identify the source file and section, the decision to keep, correct or replace the advice, the Go source supporting it, and the example or check that verifies it. For a design recommendation, state when it applies and which trade-off drives the choice. Fix conflicting runnable examples and summaries in the old note as well as the handbook. Apply this rule across the whole book, preserving each section’s reading status.

## Delivery order

**Start with Sprint 1.** The first milestone is a verified handbook covering the reading reported through **printed p. 120 [PDF 134]**. Sprints 1–6 deliver that milestone. Sprints 7–10 complete the whole-book reference audit and can proceed independently of reading progress. Sprint numbers describe the editing order. Note numbers preserve the beginner-to-advanced reading order from the [[Go/Concurrency in Go/Go Concurrency Handbook Refactoring Plan|refactoring plan]].

| Sprint | Deliverable | Depends on |
|---|---|---|
| 1 · Handbook pilot | Index, maintenance prompt and note 3 | Ready |
| 2 · Ownership and synchronization | Notes 1, 2 and 4 | Pilot format from 1 |
| 3 · Channels and time | Note 5 | Pilot format from 1 |
| 4 · Cancellation and pipelines | Notes 6 and 7 | Joining from 1 and channel behavior from 3 |
| 5 · Fan-out, fan-in and tee | Note 8 through the tee introduction | Ownership from 2 and shutdown contract from 4 |
| 6 · Integration and verification | Checked examples and navigation across notes 1–8 | Sprints 1–5 |

Use the checkboxes for implementation progress. The [[Go/Concurrency in Go/README|book tracker]] records reading separately. For each merged note, include exact pages or web sections, label supplementary material and proposed practice with 🤖, update the index and add a backlink at the source. Keep a short record of the commands and outcomes used to check each example.

## Sprint 1 · Establish the handbook with a runnable pilot

**Source:** Ch. 3 pp. 37–49, the Goroutine source note and Anton’s *Wait groups*. Follow the [[Linux/Linux Handbook/AI Prompt - Linux Handbook|Linux Handbook maintenance and note template]].

- [x] Create the index and local maintenance prompt in `Go/Go Concurrency Handbook/`. Reserve the 13 note numbers from the plan. Link written notes and display future titles as plain text.
- [x] Write **3. Goroutine Lifetime and Joining**. Correct the source note’s Go 1.24 claim. Contrast a variable declared by the loop under Go 1.22+ semantics with one declared outside and reused by assignment.
- [x] Show the joining contract with both add-before-launch and Go 1.25’s `WaitGroup.Go`. Explain who starts the work, who waits and the callback’s panic constraint.
- [x] **Acceptance:** Hold workers behind a start signal until the loop finishes. Check the collected values for both declarations independent of output order, and show that the join completes. Review the pilot’s depth, source table and navigation before reusing its layout.

## Sprint 2 · Make ownership and synchronization precise

**Source:** Ch. 1 pp. 4–20, Ch. 2 pp. 23–35, Ch. 3 pp. 49–64 and Ch. 4 pp. 85–89. Merge the Race Condition, Atomicity, Parallelism & Concurrency, Sync and Confinement notes.

- [x] Write **1. Concurrency, Parallelism and Ownership**. Use one backend example to show how a single owner or a lock can preserve an invariant.
- [x] Write **2. Data Races, Atomicity and Progress**. Separate unsafe concurrent access, a broken multi-step decision, and failures of progress. Correct the source wording about an unshared increment.
- [x] Write **4. Locks, Conditions, Once and Pool**. Replace the dependable-connection-pool example with temporary buffer reuse. Remove or measure the allocation claim. Move the Goroutine note’s locking material here.
- [x] **Acceptance:** In an isolated example, observe the race detector flag a shared counter. In a separate reservation example, force two individually synchronized checks to see the last unit available. Show the invariant failing, then protect the full decision and verify exactly one reservation succeeds.

## Sprint 3 · Establish channel and timer behavior

**Source:** Ch. 3 pp. 64–83, Ch. 4 pp. 89–90, the Channel and For Select Loop notes, and Anton’s *Channels* and *Time*.

- [x] Write **5. Channels, Select and Timeouts**. Cover ownership of closure, buffering, blocked operations, closed and nil inputs, and the behavior of a ready default case.
- [x] Distinguish a timeout reset per item from a deadline for the whole stream. Trace the timer-channel changes from Go 1.23 through Go 1.27 against the sources in the plan.
- [x] **Acceptance:** Demonstrate draining a closed buffered channel and disabling its case with a nil channel. Use controlled or virtual time to test the two timeout policies on the same event sequence and show when each expires.

## Verification · Sprints 1–3

Verified on 2026-12-08 with `go1.27.1 linux/amd64`, module directive `go 1.27`. The runnable files live in `Go/Go Concurrency Handbook/Examples/`. Checks ran on a scratch copy. These are editorial checks. The [[Go/Concurrency in Go/README|book tracker]] records learner progress.

```bash
go vet ./...
go test -timeout 15s -v ./...
go test -race -count=20 -timeout 30s ./...
```

All three commands passed. The deliberately racy program ran separately. The updated source snippets for the goroutine measurement, temporary buffer and full channel also ran under the race detector. Checked 142 Obsidian links and anchors, neighbor navigation, code fences and Mermaid structure.

### Sprint 1 · Goroutine lifetime and joining

| Source and section | Decision and contract | Check and result |
|---|---|---|
| [[Go/Concurrency in Go/03 - Chapter Three/1.Goroutine\|Goroutine]] · Closures and Loop Variables | Correct the language boundary to Go 1.22 for declarations. Assignment to an outer variable still reuses it. [Loop semantics](https://go.dev/blog/loopvar-preview) | `TestLoopDeclaredVariable` and `TestLoopAssignedVariable` gate reads until the loop finishes. Both joins returned, with sorted values `[1 2 3]` and `[3 3 3]`. |
| Same source · Fork-Join and Using WaitGroup | Keep registration before launch with deferred `Done`. Use `WaitGroup.Go` for direct launch-and-join on Go 1.25+. Use `errgroup` when the caller needs a worker error. [WaitGroup.Go](https://pkg.go.dev/sync#WaitGroup.Go) · [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) | The two gated tests exercise manual registration and `Go` through completion. The error-handling recommendation follows the package contract. |
| [[Go/Go Concurrency Handbook/3. Goroutine Lifetime and Joining\|Pilot note]] | Use an example-led lifetime explanation, exact book pages, collapsed recall answers and links to the index and neighboring notes. | Reviewed the pilot before applying the layout to notes 1, 2, 4 and 5. |

### Sprint 2 · Ownership and synchronization

| Source and section | Decision and contract | Check and result |
|---|---|---|
| [[Go/Concurrency in Go/02 - Chapter Two/Parallelism & Concurrency\|Parallelism & Concurrency]] · Overlapping Times and Memory Access Synchronization, and [[Go/Concurrency in Go/04 - Chapter Four/1.Confinement\|Confinement]] · Ad Hoc and Lexical Confinement | Keep CSP and explicit ownership. Update timing and aliasing claims. Use one owner for a command-driven workflow or a mutex for a short shared-state operation. [Go memory model](https://go.dev/ref/mem) | `TestSingleOwner` and `TestReservationUnderOneLock` both grant one reservation. |
| [[Go/Concurrency in Go/01 - Chapter One/Atomicity\|Atomicity]] · Increment, and [[Go/Concurrency in Go/01 - Chapter One/Race Condition\|Race Condition]] · Synchronizing Memory Access and Progress | Correct the ordinary increment example. Use a typed atomic for an independent scalar. Keep availability and grant in one critical section. Distinguish unsafe accesses and invariant failure from failed progress. [Go memory model](https://go.dev/ref/mem) · [Typed atomics](https://pkg.go.dev/sync/atomic) | `TestAtomicCounter` asserted 2,000 increments. `TestSplitCheckViolatesInvariant` forced two successful checks and measured two grants with stock −1 under `-race`. The fixed test produced one grant and stock 0. |
| [[Go/Concurrency in Go/03 - Chapter Three/1.Goroutine\|Goroutine]] · Locking, and [[Go/Concurrency in Go/03 - Chapter Three/2.Sync\|Sync]] · Once and Pool | Consolidate lock and condition guidance in note 4. Replace the connection cache with temporary buffers and remove the unverified Pool allocation and timing claims. [sync contracts](https://pkg.go.dev/sync) | `TestConditionPublishesState`, `TestOncePublishesValue` and `TestScratchBuffer` passed. The buffer test asserts results independently of reuse. |

`GORACE=exitcode=66 go run -race ./racycounter` produced `WARNING: DATA RACE` on the shared `total++`. The program exited with status 66, reported by the `go run` wrapper as a failed command.

### Sprint 3 · Channels and time

| Source and section | Decision and contract | Check and result |
|---|---|---|
| [[Go/Concurrency in Go/03 - Chapter Three/3.Channel\|Channel]] · Buffered Channels, Nil Channels and Ownership | Keep closure with the sole producer or sender coordinator. Correct nil and closed-channel behavior, replace the shared-buffer example, and explain capacity as bounded pending work. [Channel types](https://go.dev/ref/spec#Channel_types) · [Go memory model](https://go.dev/ref/mem) | `TestDrainClosedChannelAndDisableCase` drained `[0 7]`, detected closure, and confirmed the default branch ran after disabling the nil input. |
| Same source · Select and Timeout, [[Go/Concurrency in Go/04 - Chapter Four/2.For Select Loop\|For Select Loop]] · Waiting and Cancellation, and [[Go/Concurrency in Go/02 - Chapter Two/Parallelism & Concurrency\|Parallelism & Concurrency]] · Channels and Select | Keep `time.After` for one-shot waits. Create an owned stream timer before the loop and reset it only when activity should extend the deadline. Document synchronous timers, Go 1.23 adoption and removal of the compatibility switch in Go 1.27. [Timer changes](https://go.dev/wiki/Go123Timer) · [Go 1.27 runtime](https://go.dev/doc/go1.27#runtime) · [testing/synctest](https://pkg.go.dev/testing/synctest) | `TestTimeoutPolicies` used arrivals at 3s and 6s. The fixed timer expired at 5s after one item and the idle timer at 11s after two items. Clean closure and reset after an unread expiration passed separately. A Go 1.27.1 test binary rejected `GODEBUG=asynctimerchan=1` at startup. |

## Sprint 4 · Give every pipeline stage a shutdown contract

**Source:** Ch. 4 pp. 90–114 and 119–120, the Preventing Goroutine Leaks and Pipelines notes, and Anton’s *Pipelines*.

- [x] Write **6. Cancellation and Goroutine Leaks**. Recover or-channel and or-done from the book. Identify the owner of the cancellation signal and how the caller observes completion.
- [x] Write **7. Pipelines and Stage Errors**. Build a finite typed generator and stage; explain the unbuffered send on p. 106, the error path, and who closes each output. Keep the higher-order-function aside optional.
- [x] **Acceptance:** Run normal exhaustion, a stage error, cancellation while waiting on an open idle input, and cancellation while forwarding to a consumer that stops early. Check output closure and worker completion in each applicable case. Use these same shutdown checks for the merge worker in Sprint 5.

## Sprint 5 · Verify parallel work and result collection

**Source:** Ch. 3 p. 83, Ch. 4 pp. 114–120, the Fan Out,Fan In note and Anton’s merging examples.

- [x] Write **8. Fan-Out, Fan-In and Tee**. Distinguish distributing jobs, collecting results and duplicating each value. Mark the full tee implementation on p. 121 as upcoming reading.
- [x] Correct the source merge worker’s unconditional input range. Make cancellation observable during both receive and send, and close the merged output after all its senders finish. Replace artifact markup and supply missing helpers in runnable examples.
- [x] Explain the CPU-worker starting point using effective runtime parallelism and the I/O-worker limit using downstream capacity. Benchmark identical finite inputs if retaining a speedup claim.
- [x] **Acceptance:** Give each job a distinct ID. Compare input and output multisets across several worker counts. Repeat the Sprint 4 idle-input and early-exit cases with multiple workers and verify the merged output closes.

## Sprint 6 · Verify the first handbook milestone

- [x] Extract the runnable examples into a scratch module, record the installed Go version and module language version, format the code, then run `go vet ./...`, `go test ./...` and `go test -race ./...`. Run intentional failure demonstrations separately and record their expected outcomes.
- [x] Reconcile the migrated book sections and overlapping *Learning Go* material against the index. Check each merged source pointer, previous/next link, reference table, Go fence and Mermaid diagram.
- [x] Check that notes 1–8 cover the confirmed pages, note 8 clearly marks partial tee coverage, and notes 9–13 have planned entries. Record which modern examples were verified by the editor and which exercises the learner reports completing.
- [x] **Acceptance:** A reader can follow the handbook from note 1 through note 8, trace each correction to its source, reproduce the checked examples, and resume the book at **printed p. 121 [PDF 135]**.

## Sprint 7 · Finish the Chapter 4 channel patterns

- [x] Refactor tee and bridge (printed pp. 120–124) in the Chapter 4 source references. Trace output ownership, delivery to both tee branches and the order in which bridge consumes inner streams. Map the results to handbook note 8.
- [x] Verify normal closure, a slow tee consumer, and cancellation while bridge waits for either an outer or an inner input. Check worker exit and output closure. [Go pipelines](https://go.dev/blog/pipelines) · [Anton’s pipelines](https://antonz.org/go-concurrency/pipelines/)

## Sprint 8 · Queuing and request cancellation

- [x] Audit the rest of Chapter 4 (pp. 124–145) for notes 9–10. Explain what happens when the queue fills, how to select a capacity, and how a child operation inherits a request deadline. Compare the book’s context examples with the standard package, including releasing derived contexts.
- [x] Fill a bounded queue and observe backpressure, then cancel its producer. Exercise parent cancellation and deadline expiry independently, checking the returned error and worker exit. [Context contracts](https://pkg.go.dev/context) · [Anton’s course, Time and Context](https://antonz.org/go-concurrency/#contents)

## Sprint 9 · Concurrency at scale

- [x] Refactor the Chapter 5 source note for notes 9–11. For error propagation and timeouts (pp. 147–160), preserve the cause across a service boundary and test classification with errors.Is or errors.As. Show when errgroup.WithContext fits sibling tasks. [Go errors](https://pkg.go.dev/errors) · [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [x] Audit heartbeats and replicated requests (pp. 161–174). Distinguish an idle worker from a failed worker. Define which response wins, cancel outstanding replicas and verify that a late result cannot strand a sender.
- [x] Audit rate limiting and recovery (pp. 174–194). Distinguish throughput, burst allowance and concurrent work. Check admission during cancellation, then simulate worker failure and supervisor shutdown. Verify that restarting terminates when the owner cancels. [Token-bucket limiter](https://pkg.go.dev/golang.org/x/time/rate) · [Anton’s course, Time and Semaphores](https://antonz.org/go-concurrency/#contents)

## Sprint 10 · Runtime, diagnostics and whole-book verification

- [x] Refactor Chapter 6 (pp. 197–212) for note 13. Check the book’s work-stealing and task/continuation discussion against the current runtime implementation. Tag scheduler details with the observed Go version. Use a trace and a finite CPU workload to illustrate the distinction between runnable and running goroutines. [Runtime scheduler source](https://go.dev/src/runtime/proc.go) · [Runtime trace](https://pkg.go.dev/runtime/trace)
- [x] Audit Appendix A (pp. 213–217) for note 12. Interpret a goroutine stack, reproduce a race report in an isolated example, and compare the ordinary goroutine profile with the 1.27 leak profile. Document which blocked workers may escape detection. [Go diagnostics](https://go.dev/doc/diagnostics) · [Go 1.27 runtime](https://go.dev/doc/go1.27#runtime) · [Anton’s testing chapter](https://antonz.org/go-concurrency/testing/)
- [x] Close the whole-book milestone by comparing the contents page with the reference map for all six chapters and Appendix A. Apply Sprint 6’s runnable-example checks to Sprints 7–10. Record the source, Go version and result for each correction. Verify that editorial completion has preserved the learner’s bookmark.

## Verification · Sprints 4–10

The editor copied `Go/Go Concurrency Handbook/Examples/` to a scratch module on 2026-12-08. The toolchain was `go1.27.1 linux/amd64`, with module directive `go 1.27`. Formatted sources and ran all passing examples together.

```bash
go vet ./...
go test -timeout 15s ./...
go test -race -count=20 -timeout 45s ./...
```

All three commands passed. The isolated `GORACE=exitcode=66 go run -race ./racycounter` produced `WARNING: DATA RACE` at the shared increment and reported exit status 66. The leak profile command is a separate, intentionally blocked probe that exits with its expected profile comparison. The learner’s reported reading and practice are tracked separately in the [[Go/Concurrency in Go/README|book tracker]]. No learner practice completion was reported in this implementation.

### Sprint 4 · Cancellation and stages

| Source and section | Decision and contract | Check and result |
|---|---|---|
| [[Go/Concurrency in Go/04 - Chapter Four/3.Preventing Goroutine Leaks|Preventing Goroutine Leaks]] · blocked reader and writer, or-channel, or-done | Keep a sole closer and give all watchers or forwarders a return path. Use a request context when the stop signal crosses an API boundary. Join workers after signaling. [Go pipelines](https://go.dev/blog/pipelines) · [context](https://pkg.go.dev/context) | `TestAnyDone` joined the watcher whose own signal stayed open. `TestOrDoneRequestCancellation` stopped a forwarder that could not deliver a received value. |
| [[Go/Concurrency in Go/04 - Chapter Four/4.Pipelines|Pipelines]] · typed stages and generators, and Preventing Goroutine Leaks · Error Handling | Keep p. 106’s unbuffered send. Carry a typed value and error, guard both channel operations and cancel unconsumed upstream work. Replace the nested receive in the old `take` select. [Select statements](https://go.dev/ref/spec#Select_statements) | Four `TestPipeline` cases established normal exhaustion, a wrapped error, idle-input cancellation and early consumer exit. The tests verify output closure and join. |

### Sprint 5 · Fan-out and fan-in

| Source and section | Decision and contract | Check and result |
|---|---|---|
| [[Go/Concurrency in Go/04 - Chapter Four/5.Fan Out,Fan In|Fan Out,Fan In]] · prime finder and merge | Replace the unconditional receive range with the checked two-select forwarding function. The coordinator joins every sender before closing. Use effective `GOMAXPROCS` to choose CPU experiments and downstream capacity for I/O. Use a finite job set and remove historical timings from the example. [Go pipelines](https://go.dev/blog/pipelines) · [Container-aware parallelism](https://go.dev/blog/container-aware-gomaxprocs) | All eight input IDs, including two jobs with the same number, appeared once with correct classification at 1, 2, 4 and 12 workers. Idle inputs and early consumer exit closed the merged output after the workers stopped. |

### Sprint 6 · Handbook integration

| Reading scope | Where to review |
|---|---|
| Ch. 1–2 and Ch. 4 Confinement | [[Go/Go Concurrency Handbook/1. Concurrency, Parallelism and Ownership|1. Ownership]] and [[Go/Go Concurrency Handbook/2. Data Races, Atomicity and Progress|2. Correctness and progress]] |
| Ch. 3 implementation primitives and Ch. 4 For-select | [[Go/Go Concurrency Handbook/3. Goroutine Lifetime and Joining|3. Lifetime]], [[Go/Go Concurrency Handbook/4. Locks, Conditions, Once and Pool|4. Synchronization]] and [[Go/Go Concurrency Handbook/5. Channels, Select and Timeouts|5. Channels and time]] |
| Ch. 4 Leaks through p. 120, and Ch. 3 effective parallelism | [[Go/Go Concurrency Handbook/6. Cancellation and Goroutine Leaks|6. Cancellation]], [[Go/Go Concurrency Handbook/7. Pipelines and Stage Errors|7. Stages]] and [[Go/Go Concurrency Handbook/8. Fan-Out, Fan-In and Tee|8. Fan-out, fan-in and tee introduction]] |
| Ch. 4 pp. 121–145, Ch. 5–6 and Appendix A | Verified editorial references through Sprint 10. Notes 9–13 remain planned, and note 8 points to the separate tee and bridge checks. |

Reconciled the [[Go/Learning Go/12. Concurrency in Go - Study Guide|Learning Go overlap]] with the same start, cancel and join contract. The final pass covered 30 notes, 256 wiki links and anchors, 116 Go fences through syntax parsing and 16 Mermaid diagrams through structural checks. The reading checkpoint remains **printed p. 120 [PDF 134]**, next **p. 121 [PDF 135]**.

### Sprint 7 · Tee and bridge

The [[Go/Go Concurrency Handbook/Editorial References/Chapter 4 - Tee, Bridge, Queuing and Context|Chapter 4 editorial reference]] maps pp. 121–124 to note 8. Tee’s two local send channels allow each branch one delivery per item. Bridge drains one inner input before advancing the outer stream. Both own output closure.

Tee tests verified both branches received the same values and closed, the fast branch waited for a slow branch, and cancellation released an abandoned send. Bridge tests verified ordered output `[1 2 3 4]`, normal closure and cancellation while waiting on either the outer or inner stream. All cases joined their workers. [Go pipelines](https://go.dev/blog/pipelines) · [Select statements](https://go.dev/ref/spec#Select_statements)

### Sprint 8 · Queuing and request cancellation

The Chapter 4 editorial reference maps pp. 124–131 to note 9 and pp. 131–145 to note 10. Use a bounded queue with a saturation policy and pass a caller-derived context through blocked operations. The one-slot queue blocked a second enqueue until the owner canceled. Separate checks returned `context.Canceled` after parent cancellation and `context.DeadlineExceeded` at 5s after the child’s own deadline. A 2s parent deadline took precedence over the child’s 5s request. The worker tests verified joins. [context](https://pkg.go.dev/context)

### Sprint 9 · Concurrency at scale

| [[Go/Concurrency in Go/05 - Chapter Five/Concurrency at Scale|Chapter 5]] section | Decision and verified result |
|---|---|
| Error Propagation and Timeouts, pp. 147–160 | Wrap at service boundaries and preserve the underlying cause. `TestServicePreservesErrorCause` verified both `errors.Is` and `errors.As`. Request timeout and cancellation tests distinguish the outcomes. [Go errors](https://pkg.go.dev/errors) · [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) |
| Heartbeats and Replicated Requests, pp. 161–174 | A heartbeat can signal an idle worker’s liveness. The test received a pulse at one virtual second and observed closure after canceling. The replica test selected the first success after an earlier failure, canceled and joined the late replica, and preserved both causes when no replica succeeded. |
| Rate Limiting and Healing Unhealthy Goroutines, pp. 174–194 | Separate rate, burst, concurrent work and waiting capacity. The test admitted an initial burst of two, waited one virtual second for the next permit and stopped waiting on cancellation. The supervisor restarted after one simulated failure, then stopped on owner cancellation. Cancellation during a restart delay prevented another attempt. [Token-bucket limiter](https://pkg.go.dev/golang.org/x/time/rate) |

### Sprint 10 · Runtime, diagnostics and whole-book review

- Reviewed [[Go/Concurrency in Go/06 - Chapter Six/Goroutines and the Go Runtime|Chapter 6]] against the installed Go 1.27.1 sources. Cross-checked `findRunnable`, `stealWork` and `runqsteal`. Reframed the tasks and continuations comparison and treated scheduler behavior as versioned. The finite `TestCPUWorkload` trace showed runnable-to-running transitions and sequential execution of both named worker regions on P0 while `GOMAXPROCS(1)` was in effect. The installed distribution lacked the prebuilt viewer, so the trace was parsed with `cmd/trace` built from its installed sources. [Go 1.27.1 runtime source](https://github.com/golang/go/blob/go1.27.1/src/runtime/proc.go) · [runtime/trace](https://pkg.go.dev/runtime/trace)

- The [[Go/Go Concurrency Handbook/Editorial References/Appendix A - Concurrency Diagnostics|Appendix A editorial reference]] reads the blocked stack and race report and compares both profiles. Running `go run ./leakprofile` showed both blocked workers in the ordinary profile and only the one waiting on the abandoned channel in `goroutineleak`. [Go 1.27 leak profile](https://go.dev/doc/go1.27#goroutine-leak-profile)

- Reconciled all six chapter entries and the appendix with the book’s contents and the handbook index. Ch. 1–3 and Ch. 4 through p. 120 feed the eight study-facing notes. Ch. 4 pp. 121–145, Ch. 5 pp. 147–194, Ch. 6 pp. 197–212 and Appendix A pp. 213–217 link to editorial references. The tee continuation and later sections keep their planned reading status.
