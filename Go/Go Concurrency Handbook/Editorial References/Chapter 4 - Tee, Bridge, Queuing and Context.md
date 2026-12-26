# Chapter 4 · Tee, Bridge, Queuing and Context

📖 Planned reading from **printed p. 121 [PDF 135]**. This editorial reference accompanies the [[8. Fan-Out, Fan-In and Tee|tee introduction]] and the planned handbook topics 9 and 10. The tests below are editor checks.

## 🔀 Tee and bridge

| Pattern | Delivery rule | Output ownership |
|---|---|---|
| Tee | A single input value is sent once to each branch on normal completion. Tee finishes both sends before reading the next value. | The tee goroutine closes both outputs. A slow branch can hold up the stream. |
| Bridge | Drain the current inner stream to completion before moving to the next stream from the outer input. | The bridge goroutine closes the linearized output. The producers own the outer and inner inputs. |

🤖 These excerpts come from `Examples/pipelines.go`. Tee uses two local send-channel variables per input. After sending to a branch, it sets only that local variable to nil to disable repeat delivery in the current iteration.

```go
pendingLeft, pendingRight := left, right
for range 2 {
	select {
	case <-done:
		return
	case pendingLeft <- value:
		pendingLeft = nil
	case pendingRight <- value:
		pendingRight = nil
	}
}
```

Cancellation can stop a tee after just one branch receives the current value. Branches therefore get the same complete stream on normal exhaustion. Keep this distinction in mind for work such as durable audits that need stronger delivery guarantees.

Bridge guards the outer receive, then calls the same cancellation-aware forwarder used by [[6. Cancellation and Goroutine Leaks|or-done]]. This implementation skips nil inner channels. An open idle inner stream holds up later streams until it closes or the owner cancels.

```go
select {
case <-done:
	return
case input, ok := <-inputs:
	if !ok {
		return
	}
	if input != nil && !forward(done, out, input) {
		return
	}
}
```

```mermaid
flowchart LR
    I["Outer stream"] --> B["Bridge"]
    B --> F["Drain inner stream 1"]
    F --> N["Drain inner stream 2"]
    N --> O["One ordered output"]
```

## 🚥 Queuing and backpressure

A queue before a stage holds work while downstream is busy. For a channel of capacity `n`, the next send without a waiting receiver blocks once all `n` slots are occupied. Bounded capacity keeps waiting work finite. It can absorb short bursts, while sustained arrival faster than service eventually fills it.

🤖 Choose capacity from the memory budget, the size of bursts the service can absorb, and its allowed queueing delay. Use measured queue wait and depth to see if the capacity matches the workload. On saturation, choose a policy explicitly: wait within a deadline, reject with an overload result, or drop according to the stream’s delivery contract. A worker limit controls concurrent execution and a queue limit controls outstanding waiting work.

From `Examples/service_test.go`, which fills a one-slot queue and cancels the blocked producer.

```go
func enqueue[T any](ctx context.Context, queue chan<- T, job T) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case queue <- job:
		return nil
	}
}
```

An already canceled call returns before trying the send. When a concurrent cancellation and a writable queue are both ready, either case can be selected. A strict admission cutoff needs its own synchronized policy.

## ⏳ Context and inherited deadlines

The request owner passes its context to child operations. A child derived with `WithTimeout` is canceled by the parent and cannot extend the parent’s deadline. Defer the returned cancel function even when the child normally finishes early. Pass the child into downstream operations that can block. After cancellation the coordinator waits for the workers it started.

```go
child, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel()
```

🤖 Use `errors.Is(err, context.Canceled)` for a canceled operation and `errors.Is(err, context.DeadlineExceeded)` for elapsed budget. The examples assert both independently and check worker exit. Context values are for request-scoped data passed through APIs. Keep routine options as explicit arguments.

## 🧪 Editor checks

```bash
go test -race -v -timeout 15s -run '^Test(Tee|Bridge|BoundedQueue|RequestCancellation|ChildHonors)'
```

- Tee delivered `[2 4 6]` to both branches and closed them. The fast branch stayed on the current value until the slow branch received it. A separate cancellation case stopped while delivery to the slow branch was blocked.
- Bridge returned `[1 2 3 4]` in inner-stream order and closed after cancellation while waiting on either input level.
- The full queue blocked the producer until cancellation. The parent-cancel check returned `context.Canceled`. The child-timeout check returned `context.DeadlineExceeded` at 5s virtual time. Both joined the worker. When the parent had a shorter deadline, the child expired at 2s.

## 📚 References

| Source | Where | Status |
|---|---|---|
| Cox-Buday, Ch. 4 | Tee and bridge pp. 121–124 [PDF 135–138] | 📖 planned · tee delivery and bridge → handbook note 8 |
| Cox-Buday, Ch. 4 | Queuing pp. 124–131 [PDF 138–145] | 📖 planned · saturation policies → note 9 |
| Cox-Buday, Ch. 4 | The context Package pp. 131–145 [PDF 145–159] | 📖 planned · request deadlines and cancellation → note 10 |
| [Go pipelines](https://go.dev/blog/pipelines), [Go context](https://pkg.go.dev/context), [Select statements](https://go.dev/ref/spec#Select_statements) | Cancellation, ownership and competing ready cases | 🤖 editorial sources |
