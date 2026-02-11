package advanced

import (
	"fmt"
	"time"
)

type ticketRequest struct {
	personId   int
	numTickets int
	cost       int
}

func ticketProcessor(requests <-chan ticketRequest, results chan<- int) {
	for request := range requests {
		fmt.Printf("Processing %d ticket(s) of person %d with total cost %d\n", request.numTickets, request.personId, request.cost)
		time.Sleep(time.Second)
		results <- request.personId
	}
}

func workerPools() {
	numRequests := 5
	price := 5
	ticketRequests := make(chan ticketRequest, numRequests)
	results := make(chan int, numRequests)

	for range 5 {
		go ticketProcessor(ticketRequests, results)
	}

	for i := range numRequests {
		ticketRequests <- ticketRequest{personId: i + 1, numTickets: (i + 1) * 2, cost: ((i + 1) * 2) * price}
	}
	close(ticketRequests)

	for range numRequests {
		fmt.Printf("t for person id: %d\n", <-results)
	}
	close(results)
}

// func worker(id int, tasks <-chan int, results chan<- int) {
// 	for task := range tasks {
// 		fmt.Printf("Worker %d processing task %d\n", id, task)
// 		time.Sleep(time.Second)
// 		results <- task * 2
// 	}
// }

// func main() {
// 	numOfWorkers := 3
// 	numJobs := 10
// 	tasks := make(chan int, numJobs)

// 	results := make(chan int, numJobs)

// 	// Create workers
// 	for i := range numOfWorkers {
// 		go worker(i, tasks, results)
// 	}

// 	for i := range numJobs {
// 		tasks <- i
// 	}
// 	close(tasks)

// 	for range numJobs {
// 		fmt.Println(<-results)
// 	}
// 	close(results)
// }
