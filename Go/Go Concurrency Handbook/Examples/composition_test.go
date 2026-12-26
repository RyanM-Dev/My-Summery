package handbook

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
)

func TestTeeClosesAfterDeliveringToBothBranches(t *testing.T) {
	var stages sync.WaitGroup
	done := make(chan struct{})
	defer close(done)
	want := []int{2, 4, 6}
	left, right := tee(done, &stages, generate(done, &stages, want...))

	var logged []int
	stages.Go(func() {
		for value := range right {
			logged = append(logged, value)
		}
	})
	var executed []int
	for value := range left {
		executed = append(executed, value)
	}
	stages.Wait()
	if !slices.Equal(executed, want) || !slices.Equal(logged, want) {
		t.Fatalf("left=%v right=%v, want %v on each branch", executed, logged, want)
	}
}

func TestTeeCancelsWithSlowBranch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		var stages sync.WaitGroup
		left, right := tee(done, &stages, generate(done, &stages, 1, 2))
		first := <-left
		synctest.Wait()
		close(done)
		stages.Wait()
		requireClosed(t, left)
		requireClosed(t, right)
		if first != 1 {
			t.Fatalf("got %d, want 1", first)
		}
	})
}

func TestTeeWaitsForSlowBranch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		var stages sync.WaitGroup
		defer func() {
			close(done)
			stages.Wait()
		}()
		left, right := tee(done, &stages, generate(done, &stages, 1, 2))
		firstLeft, leftOK := <-left
		synctest.Wait()
		select {
		case value, ok := <-left:
			t.Fatalf("fast branch advanced before slow branch: got %d, open=%t", value, ok)
		default:
		}
		firstRight, rightOK := <-right
		secondLeft, secondLeftOK := <-left
		secondRight, secondRightOK := <-right
		stages.Wait()
		requireClosed(t, left)
		requireClosed(t, right)
		if !leftOK || !rightOK || !secondLeftOK || !secondRightOK ||
			firstLeft != 1 || firstRight != 1 || secondLeft != 2 || secondRight != 2 {
			t.Fatalf("left=%v right=%v, want [1 2] on both",
				[]int{firstLeft, secondLeft}, []int{firstRight, secondRight})
		}
	})
}

func TestBridgeDrainsOneStreamAtATime(t *testing.T) {
	var stages sync.WaitGroup
	done := make(chan struct{})
	defer close(done)
	first := generate(done, &stages, 1, 2)
	second := generate(done, &stages, 3, 4)
	inputs := generate(done, &stages, first, nil, second)
	var got []int
	for value := range bridge(done, &stages, inputs) {
		got = append(got, value)
	}
	stages.Wait()
	if !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Fatalf("got %v, want [1 2 3 4]", got)
	}
}

func TestBridgeCancelsWhileWaiting(t *testing.T) {
	for _, waitOn := range []string{"outer", "inner"} {
		t.Run(waitOn, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				done := make(chan struct{})
				var stages sync.WaitGroup
				inputs := make(chan (<-chan int))
				out := bridge(done, &stages, inputs)
				if waitOn == "inner" {
					inputs <- make(chan int)
				}
				synctest.Wait()
				close(done)
				stages.Wait()
				requireClosed(t, out)
			})
		})
	}
}
