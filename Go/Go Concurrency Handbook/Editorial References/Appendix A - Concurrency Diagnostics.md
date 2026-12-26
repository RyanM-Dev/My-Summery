# Appendix A · Concurrency Diagnostics

📖 Planned reading, printed pp. 213–217 [PDF 227–231]. Editorial source for handbook note 12. See [[6. Cancellation and Goroutine Leaks|Cancellation and Goroutine Leaks]] for the already-covered shutdown contract.

## 🧭 Read a goroutine stack

Start at the goroutine header. A state like `[chan receive]` tells you where the goroutine was blocked when sampled. The first application frame identifies the function and source line. A `created by` frame tells you where the goroutine was started. Use both locations to find the lifetime owner and the event the blocked operation needs.

In the handbook profile probe, `main.waitReachable` waits to receive from the global shutdown channel. Its stack shows a channel receive even though the controlling goroutine can still close that channel. A blocked state alone gives you a place to investigate.

## 🔬 Race detection

🤖 From `Examples/`, run the passing tests and the intentional race separately.

```bash
go test -race ./...
GORACE=exitcode=66 go run -race ./racycounter
```

The counter’s report identifies a read and a previous write at the same increment, as well as where both workers were started. The command intentionally fails. Check actual stage completion separately with explicit joins, and assert application rules such as one reservation for one unit of stock. The race detector only sees exercised accesses. [Go race detector](https://go.dev/doc/articles/race_detector)

## 🔍 Compare ordinary and leak profiles

| Profile | What to look for |
|---|---|
| `goroutine` | All current goroutine stacks, including expected idle workers. Look for groups accumulating at the same operation. |
| `goroutineleak` on Go 1.27 | Permanently blocked goroutines whose blocking primitive is unreachable from runnable work or from work that runnable goroutines could unblock. A reachable primitive can hide a logical leak from this profile. |
| `block` and `mutex` | Sampled blocking and lock contention. These profiles address waiting cost and contention. |

🤖 Run the isolated profile probe. It observes two blocked goroutines. The main goroutine retains one channel through a global and releases that worker at the end. The other channel is retained only by its abandoned receiver. That receiver remains blocked until the example process exits.

```bash
go run ./leakprofile
```

```text
goroutine:     reachable=true abandoned=true
goroutineleak: reachable=false abandoned=true
```

The probe uses `pprof.Lookup(name).WriteTo(..., 1)` to compare the two profile summaries. With the installed Go 1.27.1 implementation, debug level 2 for `goroutineleak` emits a full stack dump and can include regular blocked goroutines. Use the filtered summary or binary profile when making the comparison. [Go 1.27 leak profile](https://go.dev/doc/go1.27#goroutine-leak-profile) · [runtime/pprof source](https://go.dev/src/runtime/pprof/pprof.go)

## 📚 References

| Source | Where | Status |
|---|---|---|
| Cox-Buday, Appendix A | Anatomy of a Goroutine Error, Race Detection and pprof, pp. 213–217 [PDF 227–231] | 📖 planned · stack and profile interpretation → handbook note 12 |
| [Go diagnostics](https://go.dev/doc/diagnostics), [runtime/pprof](https://pkg.go.dev/runtime/pprof), [Go 1.27 runtime](https://go.dev/doc/go1.27#runtime) | Runtime diagnostics and leak profile behavior | 🤖 editorial sources |
