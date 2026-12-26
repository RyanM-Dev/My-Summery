package handbook

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
)

func requireClosed[T any](t *testing.T, input <-chan T) {
	t.Helper()
	if value, ok := <-input; ok {
		t.Fatalf("got %v, want closed channel", value)
	}
}

func TestAnyDone(t *testing.T) {
	var watchers sync.WaitGroup
	if anyDone(&watchers, nil) != nil || anyDone(&watchers) != nil {
		t.Fatal("wanted a disabled result with no active signals")
	}
	idle := make(chan struct{})
	shutdown := make(chan struct{})
	done := anyDone(&watchers, nil, idle, shutdown)
	close(shutdown)
	<-done
	watchers.Wait()
}

func TestOrDoneRequestCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var stages sync.WaitGroup
		input := make(chan int)
		out := orDone(ctx.Done(), &stages, input)
		input <- 7
		synctest.Wait()
		cancel()
		stages.Wait()
		requireClosed(t, out)
	})
}

func parseCount(value string) (int, error) {
	count, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse count %q: %w", value, err)
	}
	return count, nil
}

func TestPipelineExhaustion(t *testing.T) {
	var stages sync.WaitGroup
	done := make(chan struct{})
	defer close(done)
	input := generate(done, &stages, "3", "7")
	out := mapStage(done, &stages, input, parseCount)

	var counts []int
	for item := range out {
		if item.Err != nil {
			t.Fatal(item.Err)
		}
		counts = append(counts, item.Value)
	}
	stages.Wait()
	if !slices.Equal(counts, []int{3, 7}) {
		t.Fatalf("got %v, want [3 7]", counts)
	}
}

func TestPipelineStageError(t *testing.T) {
	done := make(chan struct{})
	var stages sync.WaitGroup
	input := generate(done, &stages, "3", "bad", "7")
	out := mapStage(done, &stages, input, parseCount)
	first, firstOK := <-out
	failure, failureOK := <-out
	close(done)
	stages.Wait()
	requireClosed(t, out)
	requireClosed(t, input)

	if !firstOK || first.Value != 3 || first.Err != nil ||
		!failureOK || !errors.Is(failure.Err, strconv.ErrSyntax) {
		t.Fatalf("got %v then %v, want 3 then a syntax error", first, failure)
	}
}

func TestPipelineIdleInputCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		input := make(chan string)
		var stages sync.WaitGroup
		out := mapStage(done, &stages, input, parseCount)
		synctest.Wait()
		close(done)
		stages.Wait()
		requireClosed(t, out)
	})
}

func TestPipelineEarlyExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		var stages sync.WaitGroup
		input := generate(done, &stages, "3", "7", "9")
		out := mapStage(done, &stages, input, parseCount)
		first, ok := <-out
		synctest.Wait()
		close(done)
		stages.Wait()
		requireClosed(t, out)
		requireClosed(t, input)
		if !ok || first.Value != 3 || first.Err != nil {
			t.Fatalf("got %v, want 3 without error", first)
		}
	})
}

type primeJob struct {
	ID     int
	Number int
}

type primeResult struct {
	Job     primeJob
	IsPrime bool
}

func checkPrime(job primeJob) (primeResult, error) {
	value := primeResult{Job: job}
	if job.Number < 2 {
		return value, nil
	}
	for divisor := 2; divisor <= job.Number/divisor; divisor++ {
		if job.Number%divisor == 0 {
			return value, nil
		}
	}
	value.IsPrime = true
	return value, nil
}

func TestFanInDistinctJobs(t *testing.T) {
	jobs := []primeJob{{1, 2}, {2, 4}, {3, 5}, {4, 9}, {5, 11}, {6, 11}, {7, 0}, {8, 25}}
	want := map[int]primeResult{}
	for _, job := range jobs {
		want[job.ID] = primeResult{Job: job, IsPrime: job.ID == 1 || job.ID == 3 || job.ID == 5 || job.ID == 6}
	}
	for _, count := range []int{1, 2, 4, 12} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			done := make(chan struct{})
			defer close(done)
			var stages sync.WaitGroup
			input := generate(done, &stages, jobs...)
			outputs := make([]<-chan result[primeResult], count)
			for i := range outputs {
				outputs[i] = mapStage(done, &stages, input, checkPrime)
			}
			seen := map[int]int{}
			for item := range fanIn(done, &stages, outputs...) {
				id := item.Value.Job.ID
				expected, ok := want[id]
				if item.Err != nil || !ok || item.Value != expected {
					t.Errorf("unexpected result: %+v", item)
				}
				seen[id]++
			}
			stages.Wait()
			for id := range want {
				if seen[id] != 1 {
					t.Errorf("job %d appeared %d times, want exactly one", id, seen[id])
				}
			}
		})
	}
}

func TestFanInIdleInputCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		var stages sync.WaitGroup
		left, right := make(chan int), make(chan int)
		out := fanIn(done, &stages, left, right)
		synctest.Wait()
		close(done)
		stages.Wait()
		requireClosed(t, out)
	})
}

func TestFanInEarlyExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		var stages sync.WaitGroup
		left := generate(done, &stages, 1, 2)
		right := make(chan int)
		out := fanIn(done, &stages, left, right)
		first, ok := <-out
		synctest.Wait()
		close(done)
		stages.Wait()
		requireClosed(t, out)
		requireClosed(t, left)
		if !ok || first != 1 {
			t.Fatalf("got %d, want 1", first)
		}
	})
}
