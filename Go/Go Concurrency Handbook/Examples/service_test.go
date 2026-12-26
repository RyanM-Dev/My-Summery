package handbook

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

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

func TestBoundedQueueBackpressure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		queue := make(chan int, 1)
		queue <- 1
		result := make(chan error, 1)
		var producer sync.WaitGroup
		producer.Go(func() { result <- enqueue(ctx, queue, 2) })

		synctest.Wait()
		select {
		case err := <-result:
			t.Fatalf("producer returned %v while the queue was full", err)
		default:
		}
		cancel()
		producer.Wait()
		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
		if len(queue) != 1 || <-queue != 1 {
			t.Fatal("canceled enqueue changed the queue")
		}
	})
}

func TestRequestCancellationAndDeadline(t *testing.T) {
	for _, tt := range []struct {
		name string
		want error
	}{
		{"parent cancellation", context.Canceled},
		{"child deadline", context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				parent, cancelParent := context.WithCancel(t.Context())
				defer cancelParent()
				child, cancelChild := context.WithTimeout(parent, 5*time.Second)
				defer cancelChild()

				var workers sync.WaitGroup
				result := make(chan error, 1)
				queue := make(chan int)
				start := time.Now()
				workers.Go(func() { result <- enqueue(child, queue, 1) })
				if tt.want == context.Canceled {
					synctest.Wait()
					cancelParent()
				}
				workers.Wait()
				if err := <-result; !errors.Is(err, tt.want) {
					t.Fatalf("got %v, want %v", err, tt.want)
				}
				if tt.want == context.DeadlineExceeded && time.Since(start) != 5*time.Second {
					t.Fatalf("deadline elapsed after %v, want 5s", time.Since(start))
				}
			})
		})
	}
}

func TestChildHonorsEarlierParentDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancelParent := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancelParent()
		child, cancelChild := context.WithTimeout(parent, 5*time.Second)
		defer cancelChild()

		start := time.Now()
		<-child.Done()
		if !errors.Is(child.Err(), context.DeadlineExceeded) || time.Since(start) != 2*time.Second {
			t.Fatalf("got %v at %v, want the parent deadline at 2s", child.Err(), time.Since(start))
		}
	})
}

func loadDeviceCount(value string) (int, error) {
	count, err := parseCount(value)
	if err != nil {
		return 0, fmt.Errorf("load device count: %w", err)
	}
	return count, nil
}

func TestServicePreservesErrorCause(t *testing.T) {
	_, err := loadDeviceCount("bad")
	var parseErr *strconv.NumError
	if !errors.Is(err, strconv.ErrSyntax) || !errors.As(err, &parseErr) || parseErr.Num != "bad" {
		t.Fatalf("expected wrapped bad count, got %v", err)
	}
}

func firstSuccessful[T any](ctx context.Context, replicas ...func(context.Context) (T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if len(replicas) == 0 {
		return zero, errors.New("no replicas")
	}

	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() {
		cancel()
		workers.Wait()
	}()

	results := make(chan result[T], len(replicas))
	for _, replica := range replicas {
		workers.Go(func() {
			value, err := replica(ctx)
			results <- result[T]{Value: value, Err: err}
		})
	}

	var failures []error
	for range replicas {
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case response := <-results:
			if response.Err == nil {
				return response.Value, nil
			}
			failures = append(failures, response.Err)
		}
	}
	return zero, errors.Join(failures...)
}

func TestReplicatedRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cancelSeen := make(chan struct{})
		got, err := firstSuccessful(t.Context(),
			func(context.Context) (int, error) { return 0, errors.New("replica unavailable") },
			func(context.Context) (int, error) {
				time.Sleep(time.Second)
				return 7, nil
			},
			func(ctx context.Context) (int, error) {
				<-ctx.Done()
				close(cancelSeen)
				return 9, nil
			},
		)
		if err != nil || got != 7 {
			t.Fatalf("got %v, %v, want 7", got, err)
		}
		select {
		case <-cancelSeen:
		default:
			t.Fatal("late replica did not observe cancellation before join")
		}
	})
}

func TestAllReplicasFail(t *testing.T) {
	left, right := errors.New("replica A failed"), errors.New("replica B failed")
	_, err := firstSuccessful(t.Context(),
		func(context.Context) (int, error) { return 0, left },
		func(context.Context) (int, error) { return 0, right },
	)
	if !errors.Is(err, left) || !errors.Is(err, right) {
		t.Fatalf("got %v, want both errors", err)
	}
}

// Pulses are best effort. The worker never waits for a monitoring reader.
func startHeartbeat(ctx context.Context, workers *sync.WaitGroup, interval time.Duration) <-chan struct{} {
	pulse := make(chan struct{}, 1)
	workers.Go(func() {
		defer close(pulse)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case pulse <- struct{}{}:
				default:
				}
			}
		}
	})
	return pulse
}

func TestHeartbeatOfIdleWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var workers sync.WaitGroup
		start := time.Now()
		pulse := startHeartbeat(ctx, &workers, time.Second)
		if _, ok := <-pulse; !ok || time.Since(start) != time.Second {
			t.Fatal("expected a heartbeat after one second during idle time")
		}
		cancel()
		workers.Wait()
		requireClosed(t, pulse)
	})
}

func rateTokens(ctx context.Context, workers *sync.WaitGroup, interval time.Duration, burst int) <-chan struct{} {
	tokens := make(chan struct{}, burst)
	for range burst {
		tokens <- struct{}{}
	}
	workers.Go(func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case tokens <- struct{}{}:
				default:
				}
			}
		}
	})
	return tokens
}

func awaitToken(ctx context.Context, tokens <-chan struct{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-tokens:
		return nil
	}
}

func TestRateAdmissionAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var refill sync.WaitGroup
		tokens := rateTokens(ctx, &refill, time.Second, 2)
		for range 2 {
			if err := awaitToken(ctx, tokens); err != nil {
				t.Fatal(err)
			}
		}
		waiting := make(chan error, 1)
		var callers sync.WaitGroup
		callers.Go(func() { waiting <- awaitToken(ctx, tokens) })
		synctest.Wait()
		select {
		case err := <-waiting:
			t.Fatalf("third admission returned %v before refill", err)
		default:
		}

		start := time.Now()
		if err := <-waiting; err != nil || time.Since(start) != time.Second {
			t.Fatalf("got %v after %v, want admission after 1s", err, time.Since(start))
		}
		callers.Go(func() { waiting <- awaitToken(ctx, tokens) })
		synctest.Wait()
		cancel()
		callers.Wait()
		refill.Wait()
		if err := <-waiting; !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want canceled", err)
		}

		available := make(chan struct{}, 1)
		available <- struct{}{}
		if err := awaitToken(ctx, available); !errors.Is(err, context.Canceled) || len(available) != 1 {
			t.Fatalf("already canceled admission consumed a token, err=%v", err)
		}
	})
}

func supervise(ctx context.Context, retryDelay time.Duration, run func(context.Context) error) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := run(ctx); err == nil {
			return nil
		}

		retry := time.NewTimer(retryDelay)
		select {
		case <-ctx.Done():
			retry.Stop()
			return ctx.Err()
		case <-retry.C:
		}
	}
}

func TestSupervisorRestartsThenShutsDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var supervisor sync.WaitGroup
		started := make(chan time.Time, 2)
		result := make(chan error, 1)
		attempts := 0
		supervisor.Go(func() {
			result <- supervise(ctx, time.Second, func(ctx context.Context) error {
				attempts++
				started <- time.Now()
				if attempts == 1 {
					return errors.New("worker failed")
				}
				<-ctx.Done()
				return ctx.Err()
			})
		})
		first, second := <-started, <-started
		cancel()
		supervisor.Wait()
		if err := <-result; !errors.Is(err, context.Canceled) || attempts != 2 || second.Sub(first) != time.Second {
			t.Fatalf("got err=%v, attempts=%d, delay=%v", err, attempts, second.Sub(first))
		}
	})
}

func TestSupervisorCancelsRetryDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var supervisor sync.WaitGroup
		result := make(chan error, 1)
		attempts := 0
		supervisor.Go(func() {
			result <- supervise(ctx, time.Second, func(context.Context) error {
				attempts++
				return errors.New("worker failed")
			})
		})
		synctest.Wait()
		cancel()
		supervisor.Wait()
		if err := <-result; !errors.Is(err, context.Canceled) || attempts != 1 {
			t.Fatalf("got err=%v, attempts=%d, want canceled after one attempt", err, attempts)
		}
	})
}
