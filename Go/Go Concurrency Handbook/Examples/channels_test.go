package handbook

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestDrainClosedChannelAndDisableCase(t *testing.T) {
	buffered := make(chan int, 2)
	buffered <- 0
	buffered <- 7
	close(buffered)
	var input <-chan int = buffered

	var got []int
	for input != nil {
		select {
		case value, ok := <-input:
			if !ok {
				input = nil
				continue
			}
			got = append(got, value)
		}
	}
	if want := []int{0, 7}; !slices.Equal(got, want) {
		t.Fatalf("drained %v, want %v", got, want)
	}

	select {
	case <-input:
		t.Fatal("a nil input cannot be ready")
	default:
		t.Logf("drained %v, nil case disabled", got)
	}
}

func waitForStream(input <-chan int, limit time.Duration, resetOnItem bool) (int, bool) {
	timer := time.NewTimer(limit)
	defer timer.Stop()
	count := 0

	for {
		select {
		case _, ok := <-input:
			if !ok {
				return count, false
			}
			count++
			if resetOnItem {
				timer.Reset(limit)
			}
		case <-timer.C:
			return count, true
		}
	}
}

func TestTimeoutPolicies(t *testing.T) {
	for _, tt := range []struct {
		name        string
		resetOnItem bool
		wantTime    time.Duration
		wantCount   int
	}{
		{"whole stream", false, 5 * time.Second, 1},
		{"per item", true, 11 * time.Second, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				input := make(chan int, 2)
				producerDone := make(chan struct{})
				start := time.Now()
				go func() {
					defer close(producerDone)
					time.Sleep(3 * time.Second)
					input <- 1
					time.Sleep(3 * time.Second)
					input <- 2
				}()

				count, timedOut := waitForStream(input, 5*time.Second, tt.resetOnItem)
				elapsed := time.Since(start)
				<-producerDone
				if !timedOut || count != tt.wantCount || elapsed != tt.wantTime {
					t.Fatalf("got timeout=%t, items=%d at %v, want timeout with %d items at %v",
						timedOut, count, elapsed, tt.wantCount, tt.wantTime)
				}
				t.Logf("expired at %v after %d item(s)", elapsed, count)
			})
		})
	}
}

func TestStreamClosesBeforeTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		input := make(chan int, 1)
		input <- 7
		close(input)
		count, timedOut := waitForStream(input, 5*time.Second, true)
		if timedOut || count != 1 {
			t.Fatalf("got timeout=%t, items=%d, want one item and clean closure", timedOut, count)
		}
	})
}

func TestResetDiscardsUnreadExpiration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		time.Sleep(2 * time.Second)

		resetAt := time.Now()
		timer.Reset(3 * time.Second)
		<-timer.C
		if got := time.Since(resetAt); got != 3*time.Second {
			t.Fatalf("timer fired %v after reset, want 3s", got)
		}
	})
}
