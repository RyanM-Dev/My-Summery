# Go Concurrency Handbook refactoring plan

[[Go/Concurrency in Go/Go Concurrency Handbook Sprints|Implementation sprints and acceptance checks]]

**Decision proposed for review · 8 December 2026.** Build a concept-based handbook at `Go/Go Concurrency Handbook/`. Keep [[Go/Concurrency in Go/README|Cox-Buday’s chapter map]] as the reading record. Use Cox-Buday for the problems and the design reasoning, Anton Zhiyanov for compact practice, and the Go specification, package contracts and release notes to settle what code can rely on today.

**Implementation status.** Sprints 1–10 are complete. The [[Go/Go Concurrency Handbook/0. Go Concurrency Handbook|handbook]] contains notes 1–8 and links to the verified editorial references for the later sections. The backlog records [[Go/Concurrency in Go/Go Concurrency Handbook Sprints#Verification · Sprints 1–3|Sprints 1–3]] and [[Go/Concurrency in Go/Go Concurrency Handbook Sprints#Verification · Sprints 4–10|Sprints 4–10]].

**Reading boundary.** You confirmed printed p. 120 [PDF 134] in the local *Concurrency in Go*. Chapters 1–3 are read. In Chapter 4 you finished the or-done wrapper and reached the introduction and opening lines of tee. The two-output delivery loop and its explanation continue on p. 121 [PDF 135]. Reading establishes exposure. Independently implementing or debugging a pattern needs its own evidence.

**Version boundary.** Use Go 1.27 semantics for contemporary examples. On the research date the official version endpoint reported 1.27.4, the installed toolchain reported 1.27.1 linux/amd64, and Anton’s July 2026 edition targets 1.26. Record the actual toolchain and module language version alongside future test results. [Release history](https://go.dev/doc/devel/release) · [Anton’s edition and approach](https://antonz.org/go-concurrency/#audience-and-approach)

## Whole-book coverage

**Editorial scope covers all six chapters and Appendix A.** Printed p. 120 is the learner’s bookmark. Reference audits and example verification can proceed for every chapter now. Keep unread sections marked 📖 planned in the study-facing handbook and record modernized guidance in the source references. For sections with no existing source note, group them under the owning chapter. Update study status only after a learner report.

| Source in the local edition | Destination and modernization work | Verification in the sprint backlog |
|---|---|---|
| Ch. 1–3, pp. 1–84 | Notes 1–5. Retain the historical motivation as context, check the language and synchronization claims, and test the examples listed below. | Sprints 1–3 and 6 |
| Ch. 4, pp. 85–145 | Notes 1 and 5–10. Carry pipeline ownership through tee and bridge, queue saturation, and request cancellation across API boundaries. | Sprints 3–8 |
| Ch. 5, pp. 147–194 | Notes 9–11. Review error propagation, deadlines, heartbeats, replicated requests, rate limits and worker recovery. Check who cancels outstanding work and what bounds its cost. | Sprint 9 |
| Ch. 6, pp. 197–212 | Note 13. Review work stealing, tasks versus continuations and the runtime interface. Distinguish the language guarantees from observations about a particular runtime build. | Sprint 10 |
| Appendix A, pp. 213–217 | Note 12. Refresh goroutine stack interpretation, race reports and pprof, including the Go 1.27 leak profile. The alphabetical index begins on p. 219 and serves as a lookup aid. | Sprint 10 and whole-book review |

## 1. What needs changing first

| Priority and source | Finding | Action and acceptance check |
|---|---|---|
| 1 · Ch. 3 pp. 41–42 · [[Go/Concurrency in Go/03 - Chapter Three/1.Goroutine\|Goroutine]] | The book illustrates a shared loop variable. The vault attributes the change to 1.24 and describes closures as automatically copying values. | Show the same gated worker loop with a variable declared by the loop and with a variable assigned outside it. Since language version 1.22 the first has fresh variables per iteration. The second still shares one. Hold workers behind a channel until the loop finishes so scheduling cannot obscure the distinction. [Go loop semantics](https://go.dev/blog/loopvar-preview) |
| 1 · Ch. 4 pp. 90–97, 114–120 · [[Go/Concurrency in Go/04 - Chapter Four/5.Fan Out,Fan In\|Fan-out and fan-in]] | The local merge worker ranges over its input, then checks cancellation while sending. A silent input that stays open strands the worker and the goroutine waiting to close the output. | State the upstream shutdown contract. For independent inputs, make both receive and send interruptible. Exercise an open, idle input and a consumer that exits after one result. Require every owned worker to return and the merge output to close. [Go pipelines](https://go.dev/blog/pipelines) · [Anton’s pipelines](https://antonz.org/go-concurrency/pipelines/) |
| 1 · Ch. 1 pp. 4–18 · [[Go/Concurrency in Go/01 - Chapter One/Atomicity\|Atomicity]] and [[Go/Concurrency in Go/01 - Chapter One/Race Condition\|Race Condition]] | The atomicity note calls an unshared increment atomic. Exclusive ownership makes it safe to perform an ordinary increment. A concurrency-safe individual operation also leaves room for a broken multi-step invariant. | Pair a racy shared counter with a race-free check-then-act bug. Identify the conflicting accesses in one and the invariant in the other. Explain exactly what each lock, channel operation or atomic operation orders. [Go memory model](https://go.dev/ref/mem) · [Race detector](https://go.dev/doc/articles/race_detector) |
| 1 · Ch. 3 pp. 59–64 · [[Go/Concurrency in Go/03 - Chapter Three/2.Sync\|Sync]] | The warm service-connection example suggests that sync.Pool provides dependable resource availability. The runtime can discard pooled items at any time. | Teach temporary scratch-buffer reuse. Keep connection limits and explicit shutdown in a separate resource-owner example. Remove unsupported memory-savings figures or reproduce them with a benchmark. [sync.Pool contract](https://pkg.go.dev/sync#Pool) |
| 2 · Ch. 3 pp. 47–49 · joining goroutines | Add-before-launch and deferred Done remain valid. Go 1.25 added WaitGroup.Go for the common launch-and-join case. | Show what Wait guarantees, who starts the work and when the first task must be registered. The function passed to Go must not panic. Label error propagation and sibling cancellation as a separate optional errgroup comparison. [WaitGroup.Go](https://pkg.go.dev/sync#WaitGroup.Go) · [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) |
| 2 · Ch. 3 pp. 78–83 · select and time | The one-shot time.After timeout remains useful. Advice about buffered timer channels, draining old values after Stop, and allocation in a hot loop needs separate treatment. | Explain the 1.23 Stop/Reset change and the removal of legacy asynchronous timer channels in 1.27. For a repeated timeout, decide whether the deadline is per item or for the whole operation before choosing where to create the timer. [Timer changes](https://go.dev/wiki/Go123Timer) · [Go 1.27](https://go.dev/doc/go1.27) |
| 2 · Ch. 3 p. 83 and Ch. 4 pp. 114–119 · worker counts | The fan-out note seeds CPU workers with NumCPU and repeats the book’s speedup as expected output. Linux container quotas can change the runtime’s effective parallelism. | For CPU work start the comparison from runtime.GOMAXPROCS(0), then measure several limits on identical finite inputs. For I/O, size against the downstream limit. Assert result membership and count across workers. Report ordering only when the design guarantees it. [Container-aware defaults since Go 1.25](https://go.dev/blog/container-aware-gomaxprocs) |
| 2 · Ch. 4 pp. 100–114 · [[Go/Concurrency in Go/04 - Chapter Four/4.Pipelines\|Pipelines]] | Printed p. 106 calls the generator’s channel buffered, but its make(chan int) creates an unbuffered channel. The local note gets that right. Other examples convert streams through interface{} and type assertions. | Keep the local correction and show the blocking point. Start with a concrete element type. Introduce a type parameter only for a stage actually reused across types. Replacing interface{} with any alone preserves the same runtime assertions. [Language specification](https://go.dev/ref/spec) |
| 3 · Modern verification for Ch. 4 leaks and time | Sleeps and observed goroutine counts make weak evidence of termination. Go 1.25 offers stable testing/synctest. Go 1.27 makes the goroutineleak profile generally available. | Prove owned-worker completion with a join. Use virtual time for deadline tests and the profile as a diagnostic supplement. A reachable blocked channel can escape profile detection. [testing/synctest](https://pkg.go.dev/testing/synctest) · [Go 1.27 runtime](https://go.dev/doc/go1.27#runtime) |

**Keep from the book.** Preserve ownership and confinement, the distinction between concurrency and parallelism, channel directions, close as a broadcast, and the rationale for fan-out and or-done. Each example should answer three questions: who owns the state or output channel, what could block, and who can make it finish? These questions also explain when a simple mutex is sufficient.

## 2. Proposed handbook index

Mirror [[Linux/Linux Handbook/0. Linux Handbook|the Linux Handbook index]] and its [[Linux/Linux Handbook/AI Prompt - Linux Handbook|maintenance rules]]. Give each concept one permanent numbered home. The book’s chapter headings stay useful as source locations. The numbers below are proposed until review, then remain stable.

| Part · number | Proposed note | Cox-Buday pages and initial scope | Anton companion |
|---|---|---|---|
| Foundations · 1 | Concurrency, Parallelism and Ownership | Ch. 2 pp. 23–35, Ch. 4 pp. 85–89. Model shared state, message passing and confinement. | Goroutines |
| Foundations · 2 | Data Races, Atomicity and Progress | Ch. 1 pp. 4–20. Distinguish shared-memory safety from deadlock, livelock and starvation. | Data races, Race conditions, Atomics |
| Building blocks · 3 | Goroutine Lifetime and Joining | Ch. 3 pp. 37–49. Start, capture and join a task. | Goroutines, Wait groups |
| Building blocks · 4 | Locks, Conditions, Once and Pool | Ch. 3 pp. 49–64. Choose the primitive from the invariant or resource lifetime. | Signaling, Data races |
| Building blocks · 5 | Channels, Select and Timeouts | Ch. 3 pp. 64–83, Ch. 4 pp. 89–90. Direction, buffering, closure, nil channels and ready cases. Show how an idle default loop can spin. | Channels, Time |
| Composition · 6 | Cancellation and Goroutine Leaks | Ch. 4 pp. 90–97 and 119–120. Signal cancellation, observe completion, combine signals and wrap foreign inputs with or-done. | Pipelines, later Context |
| Composition · 7 | Pipelines and Stage Errors | Ch. 4 pp. 97–114. Typed generators, transformations, stages, short-circuit consumers and error ownership. | Pipelines |
| Composition · 8 | Fan-Out, Fan-In and Tee | Ch. 4 pp. 114–120. Workers divide jobs, a merge collects results, a tee duplicates each value. The rest of tee on p. 121 and bridge on pp. 122–124 are planned additions. | Pipelines, later Semaphores |
| Service design · 9 | Queues, Limits and Backpressure | Planned for Ch. 4 pp. 124–131 and Ch. 5 rate limiting. Link back to channel capacity in note 5. | Semaphores |
| Service design · 10 | Context, Deadlines and Failure Propagation | Planned for Ch. 4 pp. 131–145 and Ch. 5. Compare a local done channel with deadlines across an API. | Context, Time |
| Service design · 11 | Health Signals and Recovery | Planned for Ch. 5 heartbeats, replicated requests and recovery. | Map relevant practice after reading |
| Diagnosis · 12 | Testing and Diagnosing Concurrent Code | Planned standalone topic. Briefly annotate relevant examples in 2, 5 and 6 with modern test methods. | Testing |
| Diagnosis · 13 | Scheduling and Runtime Parallelism | Ch. 3 p. 83 supplies a short GOMAXPROCS reference for note 8. Reserve the full runtime note for Ch. 6. | Internals |

### How the existing notes feed the index

- **Chapters 1 and 2.** Merge the two Ch. 1 notes into 2. Route the CSP and parallelism note to 1 and point its repeated channel examples to 5.
- **Chapter 3.** Split the long Goroutine note by content. Joining belongs in 3, its locking examples in 4, and runtime measurements in the later 13. Merge Sync into 4 and Channel into 5. Keep shared ownership explanations in 1.
- **Chapter 4.** Route Confinement → 1, For Select Loop → 5, Preventing Goroutine Leaks → 6, Pipelines → 7 and Fan Out,Fan In → 8. Recover the studied or-channel, error handling and or-done sections from the book where the chapter map has no dedicated note. The Monad And HigherOrderFunction file is an optional aside linked from Pipelines. Keep it outside the prerequisite chain.
- **Other sources.** Review [[Go/Learning Go/12. Concurrency in Go - Study Guide|Learning Go’s concurrency guide]] for overlap and retain its source identity. Audit the existing Ch. 5 and Ch. 6 files in Sprints 9 and 10. Their presence does not establish reading or practice.

## 3. How Anton fits into the work

Anton assumes prior knowledge of Go interfaces and errors. Start each companion session at the matching concurrency problem. Use the public chapters for comparison and an original local exercise for feedback. The full interactive exercise suite and PDF require purchase. The plan works with the public material. [Audience, contents and access](https://antonz.org/go-concurrency/#audience-and-approach)

| When | Read or revisit | 🤖 Proposed practice and observable result |
|---|---|---|
| After notes 2–4 | Data races, Race conditions, Wait groups | Two reservations contend for one unit of inventory. Reproduce the invariant failure even when each individual access is synchronized. Protect the full decision and check that exactly one reservation succeeds. [Wait groups](https://antonz.org/go-concurrency/wait-groups/) |
| After notes 5–7 | Pipelines, especially cancellation and merging several inputs | Forward a stream of device events. Consume one event, cancel, and show that a forwarder blocked on either input or output can exit. Distinguish a request to stop from the completion signal. [Pipelines](https://antonz.org/go-concurrency/pipelines/) |
| After note 8 | Revisit the pipeline merge alongside the book’s tee introduction | On a finite input, show that workers collectively receive each job once. After reading p. 121, extend the exercise so each tee consumer receives every value. Include one slow consumer to expose backpressure. [Pipelines](https://antonz.org/go-concurrency/pipelines/) |
| Later, alongside notes 9–13 | Time, Context, Semaphores, Testing and Internals | Run a deadline case under virtual time, then measure a bounded worker pool. Track the learner’s exercise results independently of article reading. [Concurrency testing](https://antonz.org/go-concurrency/testing/) |

## 4. Structure of each reference

Use an index named `0. Go Concurrency Handbook.md`, with How to Use It, a Mermaid learning order, part tables, Sources and Keeping It Up to Date. Follow the Linux index’s ✅ written, 🟡 written with more to merge, and 📖 planned statuses. Planned standalone topics appear as plain text in the index until there is studied material for them.

Each numbered note opens with index, part, and previous/next **existing** notes, a question the note answers, and a collapsed contents block. Lead with a concrete situation, explain the mechanism, then work through a small example and its failure mode. Use a Mermaid sequence diagram where send, cancellation and completion have different owners. Finish with collapsed interview answers, hands-on practice, Quick Reference, Things to Remember, Pro Tips, Related Topics and References.

Example of the final References table for note 8, after the initial merge:

| Source | Where | Status |
|---|---|---|
| Cox-Buday, Ch. 4 | pp. 114–120 [PDF 128–134] | ✅ studied · fan-out, fan-in, tee introduction |
| Cox-Buday, Ch. 4 | pp. 121–124 [PDF 135–138], up to Queuing | 📖 planned · 🔁 tee purpose already covered · 🆕 delivery to both outputs and bridge → note 8 |
| Anton, Pipelines | Merging channels | 🔭 optional practice · learner completion open |
| Go project | Go 1.25 runtime defaults | 🤖 editorial source for the CPU-budget example |

Carry the visible 🤖 marker into supplementary passages and proposed exercises. Track which pages were read separately from which examples ran and who ran them. Add a “📘 Merged into” pointer to each source note after its material lands. Use source-specific page ranges or web section names so the next update can change one row accurately.

## 5. Implementation order and definition of done

| Pass | Deliverable after approval | Acceptance check |
|---|---|---|
| 1 · Index and pilot | Create the index and local maintenance prompt. Write **3. Goroutine Lifetime and Joining** as the pilot. Preserve the existing source paths. | Pilot has correct 1.22 and 1.25 version boundaries, one runnable join example, local source backlink, and page-level references. Review this note’s depth before applying the format throughout. |
| 2 · Foundations and primitives | Merge 1, 2, 4 and 5. Consolidate repeated mutex/channel material. Correct misleading wording at the source where it could still be read independently. | Each primitive has one canonical explanation. Cross-check memory-ordering claims, timer behavior and Pool guarantees with their owning documentation. |
| 3 · Patterns through p. 120 | Merge 6–8. Replace embedded xaiArtifact markup with fenced Go in migrated examples. Restore missing helper definitions or mark excerpts explicitly. Include the tee introduction, with the remaining implementation queued. | Run finite pipeline cases for normal exhaustion, silent input plus cancellation, early consumer exit and unordered results. A single owner closes each output after its senders finish. |
| 4 · Verification and navigation | In a scratch Go module, format complete examples and run go vet ./..., go test ./... and go test -race ./... on supported local tooling. Use synchronization or synctest for time-sensitive assertions. Benchmark only performance claims retained in the notes. | Record toolchain, module directive, tested examples and actual outcomes. Keep intentionally racy demonstrations isolated from passing examples. Verify Obsidian links, neighbor navigation, code fences, Mermaid and every source pointer. |
| 5 · Complete the book audit | Execute Sprints 7–10 for the rest of Ch. 4, Ch. 5–6 and Appendix A. Refactor each source reference against the current contracts, including unread sections. | Verify the later examples and reconcile the entire table of contents against the source map. Carry unread status forward until the learner reports progress. |

**Pilot review.** The index and note 3 established the layout and verified the loop capture correction. Notes 1, 2 and 4–8 use that layout.
