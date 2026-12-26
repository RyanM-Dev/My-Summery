package handbook

import (
	"runtime"
	"runtime/trace"
	"sync"
	"testing"
)

func TestCPUWorkload(t *testing.T) {
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)

	ctx := t.Context()
	start := make(chan struct{})
	var workers sync.WaitGroup
	var sums [2]int64
	const count int64 = 2_000_000
	for i := range sums {
		workers.Go(func() {
			<-start
			trace.WithRegion(ctx, "cpu batch", func() {
				var sum int64
				for value := int64(1); value <= count; value++ {
					sum += value
				}
				sums[i] = sum
			})
		})
	}
	close(start)
	workers.Wait()
	want := count * (count + 1) / 2
	if sums != [2]int64{want, want} {
		t.Fatalf("got %v, want %d from each worker", sums, want)
	}
}
