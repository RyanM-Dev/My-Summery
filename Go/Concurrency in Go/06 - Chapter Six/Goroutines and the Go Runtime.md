# ⚙️ Goroutines and the Go Runtime

📖 Planned reading, printed pp. 197–212 [PDF 211–226]. This source has been audited for handbook note 13. Go 1.27.1 linux/amd64 is the observed runtime for the checks below.

> **Book:** *Concurrency in Go: Tools and Techniques for Developers*, Katherine Cox-Buday, Ch. 6  
> **Focus:** How the Go runtime schedules goroutines and why its implementation details should inform, but not dictate, application design.

## 📖 Chapter Overview

A goroutine is a function executing concurrently under the Go runtime. It is not a one-to-one wrapper around an operating-system thread. The runtime multiplexes many goroutines over a smaller or comparable set of OS threads, allowing blocking and ready work to be managed efficiently.

The scheduler model helps explain responsiveness and parallelism, but it is an implementation model. Write programs against language and library guarantees, not assumptions about a particular scheduler algorithm or runtime version.

## 🧩 The G, M, P Model

The runtime is commonly described using three scheduler entities:

| Name | Role |
|---|---|
| **G** | A goroutine: its stack, instruction state, and scheduling metadata |
| **M** | An OS thread that executes Go code |
| **P** | A logical processor holding resources needed to execute Go code; there are at most `GOMAXPROCS` Ps |

A goroutine that is ready to run needs a P and an M. A running goroutine may block on a channel, lock, system call, or other event. The runtime can then schedule another runnable goroutine, subject to the kind of blocking operation and runtime mechanisms involved.

```mermaid
flowchart LR
    Q[Runnable goroutines] --> P1[P: local run queue]
    P1 --> M1[M: OS thread]
    M1 --> CPU[Execute Go code]
    M1 --> B[Blocking operation]
    B --> W[Wait for event]
    W --> Q
    P1 -. steal work when needed .-> P2[P: another run queue]
```

## 🧺 Work Stealing

🤖 In the Go 1.27.1 source, `findRunnable` can look for local or global work, poll the network and try stealing from other Ps. Under the conditions in `stealWork`, `runqsteal` can take a batch from another P’s runnable queue, put remaining stolen work on its local queue and return one runnable goroutine. These are implementation details. Use documented synchronization for ordering. [Go 1.27.1 runtime source](https://github.com/golang/go/blob/go1.27.1/src/runtime/proc.go)

## 🔀 Tasks and Continuations

In the book’s comparison, a scheduler may move a forked task or the continuation of the parent after the fork. The distinction explains different ways to distribute work. In Go 1.27.1 the run queues hold runnable goroutines, which may have just started or may be resuming. Application code does not control which one another P may steal.

🤖 The book’s discussion of CPU loops with limited preemption is historical. Go added asynchronous preemption in 1.14. A CPU loop still needs to check cancellation when the application requires it to stop. Scheduling another goroutine and canceling a calculation are separate operations. [Go 1.14 runtime changes](https://go.dev/doc/go1.14#runtime)

## 🎚️ `GOMAXPROCS` and Parallel Execution

`GOMAXPROCS` sets the maximum number of operating-system threads that can simultaneously execute Go code on behalf of the program. It is not the maximum goroutine count. Thousands of goroutines can exist while only a smaller number are actively executing Go instructions at once.

```go
// Runtime GOMAXPROCS controls simultaneous execution of Go code.
// It does not limit how many goroutines can be created.
n := runtime.GOMAXPROCS(0) // read current setting without changing it
fmt.Printf("Go execution processors: %d\n", n)
```

I/O-heavy programs can benefit from many goroutines because blocked operations do not all need a CPU at once. CPU-bound programs are constrained by available execution capacity. Benchmark realistic workloads before manually changing `GOMAXPROCS`; container CPU limits and Go version behavior affect the right choice.

## 🧵 Goroutine Stacks and Lifecycle

Goroutines begin with small stacks that can grow and shrink as needed. This is one reason goroutines are cheaper than dedicating a large fixed stack to every task, but they are not free: stacks, scheduler metadata, retained references, open resources, and queued work all consume memory.

The runtime does not automatically terminate a goroutine because its result is no longer needed. The program must arrange its lifetime: cancellation, channel closure, a finite input stream, or another explicit completion signal. This connects runtime scheduling back to the leak prevention patterns in Chapter 4.

## 📈 Observe Instead of Guessing

Use runtime and tooling evidence to understand a concurrency problem:

```bash
go test -race ./...
go test -run '^$' -bench . -benchmem ./...
go tool pprof cpu.prof
```

The race detector finds races only on execution paths exercised by that run; a clean run does not prove race freedom. Profiling can show CPU, blocking, mutex, and goroutine behavior depending on how profiles are collected. A goroutine count alone does not identify a leak; inspect whether goroutines are accumulating and what they are blocked on.

The runtime exposes diagnostics through `runtime/pprof`, execution traces, and `net/http/pprof` when explicitly registered. Protect profiling endpoints in deployed services: diagnostic output may reveal internal behavior and must not be exposed indiscriminately.

## ⚖️ Runtime Model and Safe Application Rules

| Runtime concept | Useful intuition | Do not infer |
|---|---|---|
| Goroutine multiplexing | Many logical tasks share runtime-managed threads | One goroutine always maps to one thread |
| Local queues and stealing | Runnable work can be balanced | Deterministic ordering or fairness |
| `GOMAXPROCS` | Upper bound on simultaneous Go code execution | A cap on goroutine count or total process threads |
| Stack growth | Goroutine stacks adjust to needs | Goroutines are cost-free |
| Preemption | Runtime can make progress despite long-running code | Every critical section can ignore synchronization |

## 🤖 Trace a Finite CPU Workload

From `Go/Go Concurrency Handbook/Examples/`, capture `TestCPUWorkload`. The test releases two workers to sum finite ranges under `GOMAXPROCS(1)`, marks two `cpu batch` regions and joins the workers. Each writes one private result slot that the caller reads after the join.

```bash
go test -run '^TestCPUWorkload$' -trace /tmp/go-concurrency-cpu.trace .
go tool trace /tmp/go-concurrency-cpu.trace
```

Look for each worker moving from runnable, meaning ready to execute, to running. In the Go 1.27.1 trace both labeled worker regions ran on the single available P, one after the other. The trace is an observation of this run and workload. The installed distribution lacked the prebuilt trace executable, so the editor compiled `cmd/trace` from the installed Go sources and used its parsed event output. [runtime/trace](https://pkg.go.dev/runtime/trace)

For profile interpretation and the Go 1.27 leak profile, see the [[Go/Go Concurrency Handbook/Editorial References/Appendix A - Concurrency Diagnostics|Appendix A editorial reference]].

## 🗂️ A Mental Model for Scheduling

```mermaid
flowchart TD
    G[Create goroutines] --> R[Runnable work]
    R -->|P available| X[Run on M / OS thread]
    X -->|blocks| W[Wait on I/O, channel, lock, timer]
    W -->|event ready| R
    X -->|completes| D[Done; resources become reclaimable]
    R -->|queue imbalance| S[Scheduler redistributes runnable work]
    S --> R
```

This model supports reasoning about throughput and blocked work. It does not replace synchronization: if goroutines share mutable data, the program still needs a happens-before relationship established by synchronization.

## 🧪 Check Your Understanding

**Q1:** What does `GOMAXPROCS` limit?

**Q2:** Why can a program have far more goroutines than OS threads?

**Q3:** What is work stealing intended to improve?

**Q4:** Does a race-free `go test -race ./...` prove the program has no data races?

**Q5:** Why must application correctness avoid relying on goroutine scheduling order?

> [!answer]- 📋 Answers
>
> **A1:** It limits the number of OS threads that may execute Go code simultaneously, not the number of goroutines.
>
> **A2:** Goroutines are runtime-managed tasks. Many can be waiting on I/O, channels, timers, or locks while fewer OS threads execute runnable Go code.
>
> **A3:** It helps distribute runnable work when one processor has less work than another, improving utilization. It does not promise order or fairness to application code.
>
> **A4:** No. The detector can report races only on paths exercised by the test run. It is valuable evidence, not a proof of all possible executions.
>
> **A5:** Scheduling order is not an application-level synchronization guarantee. Use explicit communication or synchronization to establish ordering and visibility.

## 📋 Quick Reference

- **G:** goroutine; **M:** OS thread; **P:** runtime resource for executing Go code.
- `GOMAXPROCS` concerns simultaneous Go execution, not goroutine count.
- Work stealing balances runnable work; it does not define business ordering.
- Goroutines need explicit lifecycle management even though the runtime schedules them.
- Use race detection, profiles, traces, and benchmarks to inspect behavior.

## 🧠 Things to Remember

- Runtime implementation details are explanatory, not synchronization contracts.
- More goroutines do not automatically mean more throughput.
- Measure under realistic CPU limits, data sizes, and dependency behavior.

## 💡 Pro Tips

- Use a worker pool when work volume or downstream capacity needs a hard bound.
- Profile before optimizing scheduler behavior.
- Keep CPU-bound tasks coarse enough that scheduling overhead does not dominate.
- Read goroutine profiles to find blocked stacks when investigating suspected leaks.

## 🔗 Related Topics

- [[Go/Concurrency in Go/03 - Chapter Three/1.Goroutine]]
- [[Go/Concurrency in Go/03 - Chapter Three/2.Sync]]
- [[Go/Concurrency in Go/03 - Chapter Three/3.Channel]]
- [[Go/Concurrency in Go/04 - Chapter Four/3.Preventing Goroutine Leaks]]
- [[Go/Concurrency in Go/04 - Chapter Four/4.Pipelines]]
- [[Go/Concurrency in Go/05 - Chapter Five/Concurrency at Scale]]
- [Go runtime package](https://pkg.go.dev/runtime)
- [Go race detector](https://go.dev/doc/articles/race_detector)
- [Go diagnostics](https://go.dev/doc/diagnostics)
