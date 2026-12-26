package main

import (
	"fmt"
	"sync"
)

func main() {
	var total int
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() {
			for range 1000 {
				total++ // Intentionally unsynchronized for the race detector.
			}
		})
	}
	workers.Wait()
	fmt.Println(total)
}
