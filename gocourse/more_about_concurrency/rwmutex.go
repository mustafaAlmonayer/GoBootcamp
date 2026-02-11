package mac

import (
	"fmt"
	"sync"
	"time"
)

var rwmu sync.RWMutex
var counter2 int

func readCounter(wg *sync.WaitGroup) {
	defer wg.Done()
	defer rwmu.RUnlock()
	rwmu.RLock()
	println(counter2)
}

func writeCounter(wg *sync.WaitGroup, value int) {
	defer wg.Done()
	defer rwmu.Unlock()
	rwmu.Lock()
	counter2 += value
	fmt.Printf("Written value %d for counter\n", value)
}

func rwmutex() {
	var wg sync.WaitGroup

	for range 5 {
		wg.Add(1)
		go readCounter(&wg)
	}
	wg.Add(1)
	time.Sleep(time.Second)
	go writeCounter(&wg, 18)

	wg.Wait()
}
