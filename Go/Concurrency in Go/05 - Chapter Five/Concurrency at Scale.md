# 🌐 Concurrency at Scale

📖 Planned reading, printed pp. 147–194 [PDF 161–208]. This source has been audited for handbook notes 9–11. The examples below are editorial checks.

> **Book:** *Concurrency in Go: Tools and Techniques for Developers*, Katherine Cox-Buday, Ch. 5  
> **Focus:** Compose goroutines and channels into operations that remain understandable under delay, failure, and load.

## 📖 Chapter Overview

Chapter 4 introduced reusable patterns. This chapter asks how those patterns behave when real work is slow, unreliable, or replicated. The central shift is from “how do I start goroutines?” to “how does work terminate, fail, recover, and stay within resource limits?”

Imagine an API querying three independent inventory replicas. It may return the first useful response, but it must still bound the wait, stop unnecessary work, report failures clearly, and avoid launching unlimited requests during a traffic spike.

```mermaid
flowchart LR
    R[Request] --> C[Context deadline]
    C --> L[Concurrency and rate limits]
    L --> W1[Replica worker 1]
    L --> W2[Replica worker 2]
    L --> W3[Replica worker 3]
    W1 --> A[Result or error]
    W2 --> A
    W3 --> A
    W1 --> H[Health signal to supervisor]
    A --> O[Return chosen outcome]
```

## 🚦 Error Propagation

Concurrent work creates multiple possible failure points. Decide which errors are fatal to the overall operation, which can be tolerated, and where each error should be recorded. A goroutine cannot return an error to its caller through the ordinary function return path; it needs an explicit result channel, a shared synchronized collector, or a structured task group.

Wrap errors with operation context while preserving their identity for `errors.Is` and `errors.As`. Avoid logging the same failure at every layer: add context as errors move upward, then log once at the boundary that owns the decision.

🤖 The application-layer example below adds operation context and keeps the parser error available to `errors.Is` and `errors.As`. It reuses `parseCount` from the [[Go/Go Concurrency Handbook/7. Pipelines and Stage Errors|pipeline example]].

```go
func loadDeviceCount(value string) (int, error) {
	count, err := parseCount(value)
	if err != nil {
		return 0, fmt.Errorf("load device count: %w", err)
	}
	return count, nil
}
```

`TestServicePreservesErrorCause` verifies both classification through `strconv.ErrSyntax` and the wrapped `*strconv.NumError` details. [Go errors](https://pkg.go.dev/errors)

With multiple failures, “first error wins” can hide useful diagnostics. Conversely, collecting every error may be wasteful when one failure makes the whole operation pointless. Make that policy explicit.

## ⏱️ Timeouts and Cancellation

A timeout is an allowed duration. A deadline is the time by which the caller needs the operation to finish. Cancellation is a signal that work should stop. In Go, `context.Context` carries cancellation and deadlines through API boundaries; it does not forcibly terminate a goroutine. Every blocking operation must observe the context or have another unblocking path.

```go
func fetch(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	return resp, nil
}
```

The caller that receives a successful `*http.Response` owns closing its body. If a worker cannot hand off the response, the worker still owns the body.

Create derived contexts near the operation that owns the deadline and always call the returned cancel function. Do not store contexts in structs or pass `nil`; pass them explicitly as the first parameter. A canceled context is cooperative: CPU loops should periodically check `ctx.Err()`, and channel sends/receives should select on `ctx.Done()`.

```go
ctx, cancel := context.WithTimeout(parent, 800*time.Millisecond)
defer cancel()

select {
case result, ok := <-results:
	if !ok {
		return zero, fmt.Errorf("result stream closed without a value")
	}
	return result, nil
case <-ctx.Done():
	return zero, fmt.Errorf("wait for result: %w", ctx.Err())
}
```

🤖 The service checks exercise parent cancellation, a child’s own deadline and an earlier parent deadline. Each intermediate API passes its caller’s context. Cancellation is followed by a worker join. For a group where one failure invalidates its siblings, `errgroup.WithContext` signals cancellation on the first non-nil error and `Wait` still joins. [context](https://pkg.go.dev/context) · [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)

See the [[Go/Go Concurrency Handbook/Editorial References/Chapter 4 - Tee, Bridge, Queuing and Context|Chapter 4 context and queue checks]] for the full admission example.

## 💓 Heartbeats

A heartbeat is a periodic signal that a long-running worker is still alive or making progress. It is useful when silence is ambiguous: a network read may simply be slow, or a worker may be stuck. Heartbeats help detect liveness; they do not prove correctness or successful completion.

Use a ticker with a clear stop path. The supervisor should define what a missed heartbeat means and whether the worker can be safely restarted. In distributed systems, heartbeat intervals must account for scheduling pauses and network jitter to avoid mistaking a slow process for a dead one.

🤖 A pulse on a time interval can establish that an idle worker still has a functioning heartbeat loop. A progress pulse tied to completed work tells a different story. A monitor interprets silence alongside the interval, workload and its own deadline. The example uses a one-slot pulse channel with nonblocking sends so slow monitoring cannot stall the sender. `TestHeartbeatOfIdleWorker` observes a pulse at one virtual second and checks output closure after owner cancellation.

## 🪞 Replicated Requests

Replicated requests send equivalent work to more than one independent backend, often returning the first acceptable response. This can reduce tail latency when one replica is slow, but increases load and can amplify an outage if used without limits.

Only duplicate operations that are safe to repeat. Reads are often repeatable; writes may need an idempotency key or deduplication. Cancel losing requests after obtaining a result, while remembering cancellation is cooperative and may not retract work already accepted by a remote service.

🤖 In the checked policy, the first observed successful reply wins. A failure is collected while the other replicas can still succeed. When all fail, the errors are joined. The coordinator cancels outstanding replicas and joins before returning. The result channel has one slot per replica, with each replica publishing at most once, so a late reply can finish even after the consumer has selected a winner. Replicas must honor cancellation for the join to end promptly. [Go errors](https://pkg.go.dev/errors)

## 🚥 Rate Limiting

Rate limiting controls how quickly work begins; concurrency limiting controls how much work is in flight. These solve different problems. A service can have a modest in-flight count and still overload a dependency by starting work too rapidly, or have a low request rate but too many long-lived requests simultaneously.

The token bucket is a common model: tokens accrue up to a capacity, and each operation consumes tokens. Capacity permits short bursts; refill rate limits sustained throughput. Place limits at the boundary that owns the constrained resource, and expose rejections, queue depth, and wait time as metrics.

| Control | Limits | Typical Go mechanism |
|---|---|---|
| Concurrency | Simultaneous work | Bounded worker pool or semaphore |
| Rate | Work starts per interval | Token bucket / `golang.org/x/time/rate` |
| Queue capacity | Waiting work | Bounded channel / explicit queue |
| Deadline | Time spent waiting | `context.WithTimeout` |

🤖 The checked teaching bucket starts with two permits and replenishes one per virtual second. The third admission waits for refill. A later waiting admission returns `context.Canceled` when its context is canceled, and an already canceled call consumes no permit. For a reusable token bucket, `rate.Limiter.Wait(ctx)` supports cancellation and deadline-aware admission. [Token-bucket limiter](https://pkg.go.dev/golang.org/x/time/rate)

## 🩹 Healing Unhealthy Goroutines

Supervision means observing worker health and deciding how to recover. A restart is useful only if the cause is transient and restarting does not repeat a harmful side effect indefinitely. Add backoff and jitter, cap retries, and distinguish permanent errors from temporary ones.

Go does not provide a universal supervisor abstraction. Design one around ownership: who starts the worker, who observes its exit, who cancels siblings, and who closes shared channels? A panic should not be treated as an ordinary error; recover only at a deliberate goroutine boundary when the process can safely continue, and preserve diagnostic information.

## 🤖 Editor Checks for Recovery and Admission

The supervisor example in `Go/Go Concurrency Handbook/Examples/service_test.go` waits one virtual second after a simulated worker failure and starts one replacement. Canceling the owner while that worker runs releases the worker and stops the supervisor. Cancellation during the restart delay prevents the replacement from starting. The example retries simulated transient errors. Real recovery also needs a classification policy, bounded attempts or elapsed time, and safe handling of side effects.

For an example of a bounded worker group with interruptible intake, forwarding and an explicit join, use the [[Go/Go Concurrency Handbook/8. Fan-Out, Fan-In and Tee|fan-in tests]]. The coordinator owns cancellation and waits before returning on failure.

```bash
go test -race -v -timeout 15s -run '^Test(Service|Replicated|AllReplicas|Heartbeat|RateAdmission|Supervisor|RequestCancellation|ChildHonors)'
```

## ⚖️ Book Pattern and Current Go Practice

| Concern | Chapter perspective | Current engineering practice |
|---|---|---|
| Cancellation | Propagate cancellation and timeouts through concurrent work | Pass `context.Context` explicitly; ensure every blocking call can exit |
| Errors | Treat error flow as part of system design | Wrap with `%w`; classify retryability at policy boundaries |
| Replication | Trade extra work for lower tail latency | Bound hedged requests, make writes idempotent, cancel losers |
| Rate | Protect downstream systems | Separate request-rate, in-flight, and queue limits; instrument all three |
| Recovery | Detect and heal failed workers | Retry only transient failures with bounded backoff, jitter, and shutdown awareness |

The book’s patterns remain useful, while details like APIs and deployment practices evolve. Verify timeouts, retry safety, and limits against the actual dependency behavior.

## 🧠 Chapter Flow

```mermaid
sequenceDiagram
    participant Caller
    participant Coordinator
    participant Limiter
    participant ReplicaA
    participant ReplicaB
    Caller->>Coordinator: request + context
    Coordinator->>Limiter: acquire capacity
    Limiter-->>Coordinator: permit
    Coordinator->>ReplicaA: query
    Coordinator->>ReplicaB: bounded duplicate query
    ReplicaB-->>Coordinator: acceptable result
    Coordinator-->>ReplicaA: cancel context
    Coordinator-->>Caller: result
```

## 🧪 Check Your Understanding

**Q1:** Why does canceling a context not guarantee a goroutine has stopped?

**Q2:** How is a rate limit different from a concurrency limit?

**Q3:** When can a replicated request make an outage worse?

**Q4:** What makes a retry safe for a write operation?

**Q5:** What can a heartbeat tell you, and what can it not prove?

> [!answer]- 📋 Answers
>
> **A1:** Context cancellation is cooperative. The goroutine must observe the context, and its current blocking operation must also be interruptible or have a cancellation path.
>
> **A2:** A rate limit bounds operation starts over time; a concurrency limit bounds how many operations are in flight at once.
>
> **A3:** Unbounded duplicates consume more downstream capacity precisely when the dependency is degraded. Replication needs strict limits and cancellation of losing requests.
>
> **A4:** The operation must be idempotent or deduplicated, commonly with a stable idempotency key whose result is stored by the receiver.
>
> **A5:** A heartbeat is evidence of recent liveness or progress. It does not prove the worker is correct, healthy in every respect, or that a business operation completed.

## 📋 Quick Reference

- Give each concurrent operation an owner, a cancellation path, and an error policy.
- Bound in-flight work, request starts, and queued work independently.
- Use deadlines that reflect the caller’s budget and dependency behavior.
- Make repeated writes idempotent before adding retries or hedging.
- Observe latency, queue depth, rejection, cancellation, retry, and worker health.

## 🧠 Things to Remember

- Context cancellation is a signal, not a goroutine kill switch.
- Fastest-replica strategies spend extra capacity to reduce tail latency.
- A restart policy without backoff can become an outage amplifier.

## 💡 Pro Tips

- Propagate one request context through every child operation.
- Release permits and stop tickers with `defer` at the scope that acquires them.
- Add jitter to retry delays to avoid synchronized retry storms.
- Treat queue size as a latency and memory decision, not just a throughput knob.

## 🔗 Related Topics

- [[Go/Concurrency in Go/04 - Chapter Four/3.Preventing Goroutine Leaks]]
- [[Go/Concurrency in Go/04 - Chapter Four/4.Pipelines]]
- [[Go/Concurrency in Go/04 - Chapter Four/5.Fan Out,Fan In]]
- [[Go/Concurrency in Go/03 - Chapter Three/2.Sync]]
- [[Go/Concurrency in Go/03 - Chapter Three/3.Channel]]
- [Go `context` package](https://pkg.go.dev/context)
- [Go rate limiter package](https://pkg.go.dev/golang.org/x/time/rate)
- [Go `errgroup` package](https://pkg.go.dev/golang.org/x/sync/errgroup)
