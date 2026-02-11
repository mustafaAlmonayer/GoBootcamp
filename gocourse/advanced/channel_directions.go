package advanced

import "fmt"

func channelDirections() {
	ch := make(chan int)
	sendData(ch)
	receiveData(ch)
}

func sendData(ch chan<- int) {
	go func(ch chan<- int) {
		for i := range 5 {
			ch <- i
		}
		close(ch)
	}(ch)
}

func receiveData(ch <-chan int) {
	for value := range ch {
		fmt.Println(value)
	}
}
