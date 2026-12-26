package handbook

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSingleOwner(t *testing.T) {
	reservations := make(chan chan bool)
	var owner sync.WaitGroup
	owner.Go(func() {
		remaining := 1
		for reply := range reservations {
			reserved := remaining > 0
			if reserved {
				remaining--
			}
			reply <- reserved
		}
	})

	var callers sync.WaitGroup
	results := make(chan bool, 2)
	for range 2 {
		callers.Go(func() {
			reply := make(chan bool, 1)
			reservations <- reply
			results <- <-reply
		})
	}
	callers.Wait()
	close(reservations)
	owner.Wait()
	close(results)

	successes := 0
	for reserved := range results {
		if reserved {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("got %d reservations, want 1", successes)
	}
}

type inventory struct {
	mu        sync.Mutex
	remaining int
	grants    int
}

func (i *inventory) available() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.remaining > 0
}

// grant requires i.mu to be held.
func (i *inventory) grant() {
	i.remaining--
	i.grants++
}

func (i *inventory) reserve() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.remaining == 0 {
		return false
	}
	i.grant()
	return true
}

func TestSplitCheckViolatesInvariant(t *testing.T) {
	stock := inventory{remaining: 1}
	checked := make(chan bool, 2)
	proceed := make(chan struct{})
	var workers sync.WaitGroup

	for range 2 {
		workers.Go(func() {
			available := stock.available()
			checked <- available
			<-proceed
			if available {
				stock.mu.Lock()
				stock.grant()
				stock.mu.Unlock()
			}
		})
	}
	first, second := <-checked, <-checked
	close(proceed)
	workers.Wait()

	if !first || !second || stock.grants != 2 || stock.remaining != -1 {
		t.Fatalf("checks %t/%t, grants %d, remaining %d", first, second, stock.grants, stock.remaining)
	}
	t.Logf("both checks saw stock, grants=%d remaining=%d", stock.grants, stock.remaining)
}

func TestReservationUnderOneLock(t *testing.T) {
	stock := inventory{remaining: 1}
	start := make(chan struct{})
	var workers sync.WaitGroup
	results := make(chan bool, 2)

	for range 2 {
		workers.Go(func() {
			<-start
			results <- stock.reserve()
		})
	}
	close(start)
	workers.Wait()
	first, second := <-results, <-results
	if first == second || stock.grants != 1 || stock.remaining != 0 {
		t.Fatalf("results %t/%t, grants %d, remaining %d", first, second, stock.grants, stock.remaining)
	}
	t.Logf("grants=%d remaining=%d", stock.grants, stock.remaining)
}

func TestAtomicCounter(t *testing.T) {
	var requests atomic.Int64
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() {
			for range 1000 {
				requests.Add(1)
			}
		})
	}
	workers.Wait()
	if got := requests.Load(); got != 2000 {
		t.Fatalf("got %d requests, want 2000", got)
	}
}
