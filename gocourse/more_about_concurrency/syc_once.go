package mac

import (
	"fmt"
	"sync"
)

var (
	once sync.Once
)

func initialize() {
	fmt.Println("only called once")
}

func syncOnce() {
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			once.Do(initialize)
		})
	}
	wg.Wait()
}
