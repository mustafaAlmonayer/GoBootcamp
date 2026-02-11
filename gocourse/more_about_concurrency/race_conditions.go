package mac

import "sync"

type counter struct {
	mu    sync.Mutex
	value int
}

func (c *counter) Increment() {
	//c.mu.Lock()
	c.value++
	//defer c.mu.Unlock()
}

func (c *counter) getValue() int {
	//c.mu.Lock()
	//defer c.mu.Unlock()
	return c.value
}

func raceConditions() {
	var wg sync.WaitGroup
	c := &counter{}

	numGoRoutines := 10

	for range numGoRoutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				c.Increment()
			}
		}()
	}
	wg.Wait()
	finalValue := c.getValue()
	println("Final Counter Value:", finalValue)
}
