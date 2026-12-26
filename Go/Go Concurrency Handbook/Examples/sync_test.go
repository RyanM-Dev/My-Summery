package handbook

import (
	"bytes"
	"sync"
	"testing"
)

func TestConditionPublishesState(t *testing.T) {
	var mu sync.Mutex
	changed := sync.NewCond(&mu)
	ready := false
	waiting := make(chan struct{})
	observed := make(chan struct{})

	go func() {
		mu.Lock()
		close(waiting)
		for !ready {
			changed.Wait()
		}
		mu.Unlock()
		close(observed)
	}()

	<-waiting
	mu.Lock()
	ready = true
	changed.Broadcast()
	mu.Unlock()
	<-observed
}

func TestOncePublishesValue(t *testing.T) {
	var once sync.Once
	var value int
	var workers sync.WaitGroup
	results := make(chan int, 2)

	for range 2 {
		workers.Go(func() {
			once.Do(func() { value++ })
			results <- value
		})
	}
	workers.Wait()
	first, second := <-results, <-results
	if first != 1 || second != 1 {
		t.Fatalf("got %d and %d, want 1 and 1", first, second)
	}
}

var scratchBuffers = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func formatLabel(device string) string {
	buf := scratchBuffers.Get().(*bytes.Buffer)
	buf.Reset()
	defer scratchBuffers.Put(buf)
	buf.WriteString("device=")
	buf.WriteString(device)
	return buf.String()
}

func TestScratchBuffer(t *testing.T) {
	first := formatLabel("alpha")
	second := formatLabel("beta")
	if first != "device=alpha" || second != "device=beta" {
		t.Fatalf("got %q and %q", first, second)
	}
}
