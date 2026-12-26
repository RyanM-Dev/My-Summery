package handbook

import "sync"

func anyDone(group *sync.WaitGroup, signals ...<-chan struct{}) <-chan struct{} {
	if len(signals) == 0 {
		return nil
	}

	out := make(chan struct{})
	var closeOnce sync.Once
	started := false
	for _, signal := range signals {
		if signal == nil {
			continue
		}
		started = true
		group.Go(func() {
			select {
			case <-signal:
				closeOnce.Do(func() { close(out) })
			case <-out:
			}
		})
	}
	if !started {
		return nil
	}
	return out
}

// forward reports whether input ended normally. Its caller owns output.
func forward[T any](done <-chan struct{}, out chan<- T, input <-chan T) bool {
	for {
		select {
		case <-done:
			return false
		case value, ok := <-input:
			if !ok {
				return true
			}
			select {
			case <-done:
				return false
			case out <- value:
			}
		}
	}
}

func orDone[T any](done <-chan struct{}, group *sync.WaitGroup, input <-chan T) <-chan T {
	out := make(chan T)
	group.Go(func() {
		defer close(out)
		forward(done, out, input)
	})
	return out
}

func generate[T any](done <-chan struct{}, group *sync.WaitGroup, values ...T) <-chan T {
	out := make(chan T)
	group.Go(func() {
		defer close(out)
		for _, value := range values {
			select {
			case <-done:
				return
			case out <- value:
			}
		}
	})
	return out
}

type result[T any] struct {
	Value T
	Err   error
}

func mapStage[In, Out any](done <-chan struct{}, group *sync.WaitGroup, input <-chan In, transform func(In) (Out, error)) <-chan result[Out] {
	out := make(chan result[Out])
	group.Go(func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case value, ok := <-input:
				if !ok {
					return
				}
				mapped, err := transform(value)
				select {
				case <-done:
					return
				case out <- result[Out]{Value: mapped, Err: err}:
				}
				if err != nil {
					return
				}
			}
		}
	})
	return out
}

func fanIn[T any](done <-chan struct{}, group *sync.WaitGroup, inputs ...<-chan T) <-chan T {
	out := make(chan T)
	var senders sync.WaitGroup
	for _, input := range inputs {
		if input != nil {
			senders.Go(func() { forward(done, out, input) })
		}
	}
	group.Go(func() {
		senders.Wait()
		close(out)
	})
	return out
}

func tee[T any](done <-chan struct{}, group *sync.WaitGroup, input <-chan T) (<-chan T, <-chan T) {
	left, right := make(chan T), make(chan T)
	group.Go(func() {
		defer close(left)
		defer close(right)
		for {
			var value T
			var ok bool
			select {
			case <-done:
				return
			case value, ok = <-input:
				if !ok {
					return
				}
			}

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
		}
	})
	return left, right
}

func bridge[T any](done <-chan struct{}, group *sync.WaitGroup, inputs <-chan <-chan T) <-chan T {
	out := make(chan T)
	group.Go(func() {
		defer close(out)
		for {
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
		}
	})
	return out
}
