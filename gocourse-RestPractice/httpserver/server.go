package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	const port string = ":3000"

	http.HandleFunc("/", func(resp http.ResponseWriter, req *http.Request) {
		fmt.Fprintln(resp, "Hello, Server!")
	})

	fmt.Printf("Starting server on port %s\n", port)
	err := http.ListenAndServe(port, nil)

	if err != nil {
		log.Fatalln("Error starting server:", err)
	}
}
