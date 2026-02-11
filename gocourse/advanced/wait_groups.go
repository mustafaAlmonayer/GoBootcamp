package advanced

import (
	"fmt"
	"sync"
	"time"
)

// =====With Channels======
func worker(id int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("worker %d done\n", id)
	results <- id * 2 // Send result to channel
}

func waitGroups() {
	var wg sync.WaitGroup
	numWorkers := 12
	results := make(chan int, numWorkers)

	wg.Add(numWorkers)

	for i := range numWorkers {
		go worker(i, results, &wg)
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("Result received: %d\n", result)
	}
}

// =====Without Channels=====

// func worker(id int, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	fmt.Printf("workder %d starting\n", id)
// 	time.Sleep(time.Second)
// 	fmt.Printf("Wroker %d is done\n", id)
// }

// func main() {
// 	var wg sync.WaitGroup
// 	numWorkers := 3
// 	wg.Add(numWorkers)

// 	for i := range numWorkers {
// 		go worker(i, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("All workers completed")
// }
