package mac

import "time"

func selectStatement() {
	ticker := time.NewTicker(1 * time.Second)
	quit := make(chan string)

	go func() {
		time.Sleep(5 * time.Second)
		close(quit)
	}()

	for {
		select {
		case <-ticker.C:
			println("Tick")
		case <-quit:
			println("Quit")
			return
		}
	}
}
