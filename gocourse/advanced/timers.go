package advanced

import (
	"fmt"
	"time"
)

func longRunningOp() {
	for i := range 20 {
		fmt.Println(i)
		time.Sleep(time.Second)
	}
}

func timers() {
	timeout := time.After(2 * time.Second)
	done := make(chan bool)

	go func() {
		longRunningOp()
		done <- true
	}()

	select {
	case <-timeout:
		fmt.Println("Op timeout")
	case <-done:
		fmt.Println("Operation completed")
	}
}

/// Better timout impl

// func longRunningOp(ctx context.Context) error {
// 	for i := 0; i < 20; i++ {
// 		select {
// 		case <-ctx.Done():
// 			return ctx.Err() // cancelled / deadline exceeded
// 		default:
// 			fmt.Println(i)
// 			time.Sleep(time.Second)
// 		}
// 	}
// 	return nil
// }

// func main() {
// 	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
// 	defer cancel()

// 	done := make(chan error, 1)

// 	go func() {
// 		done <- longRunningOp(ctx)
// 	}()

// 	select {
// 	case err := <-done:
// 		fmt.Println("Operation completed:", err)
// 	case <-ctx.Done():
// 		fmt.Println("Op timeout:", ctx.Err())
// 	}
// }

// func main() {
// 	timer := time.NewTimer(2 * time.Second)
// 	fmt.Println(timer.Stop())
// 	timer.Reset(1 * time.Second)
// 	<-timer.C // blocking
// 	fmt.Println("Timer expired")
// }
