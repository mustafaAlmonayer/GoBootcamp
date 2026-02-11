package mac

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func printNumbers() {
	for i := range 5 {
		fmt.Println(i)
		time.Sleep(500 * time.Millisecond)
	}
}

func printLetters() {
	for _, letter := range "ABCDE" {
		fmt.Println(string(letter))
		time.Sleep(500 * time.Millisecond)
	}
}

func heavyTask(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Task %d is starting\n", id)
	for range 100_000_000 {
	}
	fmt.Printf("Task %d is completed\n", id)
}

func cvp() {
	// go printNumbers()
	// go printLetters()
	// time.Sleep(3 * time.Second)

	numThreads := 4

	runtime.GOMAXPROCS(numThreads)

	var wg sync.WaitGroup
	for i := 1; i <= numThreads; i++ {
		wg.Add(1)
		go heavyTask(i, &wg)
	}
	wg.Wait()
}
