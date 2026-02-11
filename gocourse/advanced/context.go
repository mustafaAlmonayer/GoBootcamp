package advanced

import (
	"context"
	"fmt"
	"time"
)

func checkEvenOdd(ctx context.Context, num int) string {
	select {
	case <-ctx.Done():
		return "Operation canceled"
	default:
		if num%2 == 0 {
			return fmt.Sprintf("%d is even", num)
		} else {
			return fmt.Sprintf("%d is odd", num)
		}
	}
}

func contextExp() {

	ctx := context.TODO()

	result := checkEvenOdd(ctx, 5)
	fmt.Println("Result with context.TODO():", result)

	ctx = context.Background()
	ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	result = checkEvenOdd(ctx, 10)
	fmt.Println("Result with context.Background():", result)

	time.Sleep(2 * time.Second)
	result = checkEvenOdd(ctx, 15)
	fmt.Println("Result after timeout:", result)

	// todoContect := context.TODO()
	// contextBkg := context.Background()

	// ctx := context.WithValue(todoContect, "name", "John")
	// fmt.Println(ctx)
	// fmt.Println(ctx.Value("name"))

	// ctx1 := context.WithValue(contextBkg, "city", "New York")
	// fmt.Println(ctx1)
	// fmt.Println(ctx1.Value("city"))

}
