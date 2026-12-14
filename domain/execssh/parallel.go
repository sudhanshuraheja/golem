package execssh

import (
	"os"
	"sync"
)

// runParallel calls run for every item, at most procs at a time, and returns when all are done or
// as soon as something arrives on quit.
func runParallel[T any](items []T, procs int, run func(T), quit <-chan os.Signal) {
	procs = max(procs, 1)
	slots := make(chan struct{}, procs)
	var wg sync.WaitGroup
	done := make(chan struct{})

	go func() {
		defer close(done)
		for _, item := range items {
			slots <- struct{}{}
			wg.Add(1)
			go func() {
				defer func() { <-slots; wg.Done() }()
				run(item)
			}()
		}
		wg.Wait()
	}()

	select {
	case <-done:
	case <-quit:
	}
}
