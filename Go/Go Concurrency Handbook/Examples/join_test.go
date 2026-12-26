package handbook

import (
	"slices"
	"sync"
	"testing"
)

func TestLoopDeclaredVariable(t *testing.T) {
	ids := []int{1, 2, 3}
	start := make(chan struct{})
	results := make(chan int, len(ids))
	var workers sync.WaitGroup

	for _, id := range ids {
		workers.Go(func() {
			<-start
			results <- id
		})
	}
	close(start)
	workers.Wait()
	close(results)

	var got []int
	for id := range results {
		got = append(got, id)
	}
	slices.Sort(got)
	if !slices.Equal(got, ids) {
		t.Fatalf("got %v, want %v", got, ids)
	}
	t.Logf("joined workers, sorted results %v", got)
}

func TestLoopAssignedVariable(t *testing.T) {
	ids := []int{1, 2, 3}
	start := make(chan struct{})
	results := make(chan int, len(ids))
	var workers sync.WaitGroup

	var id int
	for _, id = range ids {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			results <- id
		}()
	}
	close(start)
	workers.Wait()
	close(results)

	var got []int
	for id := range results {
		got = append(got, id)
	}
	want := []int{3, 3, 3}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	t.Logf("joined workers, results %v", got)
}
