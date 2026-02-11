package advanced

import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

func signals() {
	sigs := make(chan os.Signal, 1)

	// Notify channel on interrupt or terminate signals
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigs
		println("Received signal:", sig.String())
		os.Exit(0)
	}()

	time.Sleep(1000 * time.Second)
}
