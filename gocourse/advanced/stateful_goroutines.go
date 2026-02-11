package advanced

import (
	"fmt"
	"time"
)

type StatefulWorker struct {
	Count int
	Ch    chan int
}

func (sw *StatefulWorker) Start() {
	go func() {
		for value := range sw.Ch {
			sw.Count += value
			fmt.Println("Count:", sw.Count)
		}
	}()
}

func (sw *StatefulWorker) Send(value int) {
	sw.Ch <- value
}

func statefulWorker() {
	stWorker := &StatefulWorker{
		Ch: make(chan int),
	}
	stWorker.Start()

	for i := range 5 {
		stWorker.Send(i)
		time.Sleep(500 * time.Millisecond)
	}
}
