package advanced

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type AtomicCounter struct {
	count int64
}

func (ac *AtomicCounter) increment() {
	atomic.AddInt64(&ac.count, 1)
}

func (ac *AtomicCounter) getValue() int64 {
	return atomic.LoadInt64(&ac.count)
}

func atomicCounters() {
	var wg sync.WaitGroup
	numGoRoutines := 10
	counter := AtomicCounter{}

	for range numGoRoutines {
		wg.Go(func() {
			for range 1000 {
				counter.increment()
			}
		})
	}
	wg.Wait()
	fmt.Println(counter.getValue())
}
