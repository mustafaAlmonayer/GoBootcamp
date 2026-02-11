package advanced

import (
	"fmt"
	"time"
)

func multiplexingUsingSelect() {

	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		time.Sleep(time.Second)
		ch1 <- 1
	}()
	go func() {
		time.Sleep(time.Second)
		ch1 <- 2
	}()

	time.Sleep(2 * time.Second)

	select {
	case msg := <-ch1:
		fmt.Println("Received from ch1:", msg)
	case msg := <-ch2:
		fmt.Println("Received from ch2:", msg)
	default:
		fmt.Println("No messages received")
	}
}
