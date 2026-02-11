package mac

import (
	"fmt"
	"sync"
	"time"
)

const bufferSize = 5

type buffer struct {
	items    []int
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
}

func newBuffer(size int) *buffer {
	b := &buffer{items: make([]int, 0, size)}
	b.notEmpty = sync.NewCond(&b.mu)
	b.notFull = sync.NewCond(&b.mu)
	return b
}

func (b *buffer) produce(item int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for len(b.items) == cap(b.items) {
		b.notFull.Wait()
	}

	b.items = append(b.items, item)
	fmt.Printf("Produced: %d\n", item)

	b.notEmpty.Signal() // wake a consumer
}

func (b *buffer) consume() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	for len(b.items) == 0 {
		b.notEmpty.Wait()
	}

	item := b.items[0]
	copy(b.items, b.items[1:])
	b.items = b.items[:len(b.items)-1]

	fmt.Printf("Consumed: %d\n", item)

	b.notFull.Signal() // wake a producer
	return item
}

func producer(b *buffer, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := range 10 {
		b.produce(i + 100)
		time.Sleep(100 * time.Millisecond)
	}
}

func consumer(b *buffer, wg *sync.WaitGroup) {
	defer wg.Done()
	for range 10 {
		b.consume()
		time.Sleep(200 * time.Millisecond)
	}
}

func syncNewCond() {
	b := newBuffer(bufferSize)
	var wg sync.WaitGroup

	wg.Add(2)
	go producer(b, &wg)
	go consumer(b, &wg)

	wg.Wait()
}
