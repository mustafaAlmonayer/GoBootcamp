package advanced

import (
	"fmt"
	"time"
)

func tickers() {

	ticker := time.NewTicker(time.Second)

	defer ticker.Stop()

	for range 5 {
		fmt.Println("Tick")
	}

}
