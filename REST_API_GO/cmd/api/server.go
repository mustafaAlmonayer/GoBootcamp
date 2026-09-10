package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Hello Root route")
	w.Write([]byte("Hello Root route"))
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Hello Students route")
	w.Write([]byte("Hello Students route"))
}

func execsHandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Hello Execs route")
	w.Write([]byte("Hello Execs route"))
}

func teachersHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method)

	fmt.Println(r.URL.Path)
	path := strings.TrimPrefix(r.URL.Path, "/teachers/")
	user := strings.TrimSuffix(path, "/")

	fmt.Println("The ID is: ", user)

	fmt.Println(r.URL.Query())

	queryParams := r.URL.Query()

	sortBy := queryParams.Get("sortBy")

	fmt.Println(sortBy)

	switch r.Method {
	case http.MethodGet:
		w.Write([]byte("Hello GET Method on Teachers Route"))
		fmt.Println("Hello GET Method on Teachers Route")
	case http.MethodPost:
		w.Write([]byte("Hello POST Method on Teachers Route"))
		fmt.Println("Hello POST Method on Teachers Route")
	case http.MethodPut:
		w.Write([]byte("Hello PUT Method on Teachers Route"))
		fmt.Println("Hello PUT Method on Teachers Route")
	case http.MethodPatch:
		w.Write([]byte("Hello PATCH Method on Teachers Route"))
		fmt.Println("Hello PATCH Method on Teachers Route")
	case http.MethodDelete:
		w.Write([]byte("Hello DELETE Method on Teachers Route"))
		fmt.Println("Hello DELETE Method on Teachers Route")
	}
	w.Write([]byte("Hello Teachers route"))
	fmt.Println("Hello Teachers Route")

}

func main() {
	const port = ":3000"

	cert := "./cmd/api/cert.pem"
	key := "./cmd/api/key.pem"

	mux := http.NewServeMux()

	mux.HandleFunc("/", rootHandler)

	mux.HandleFunc("/teachers/", teachersHandler)

	mux.HandleFunc("/students/", studentsHandler)

	mux.HandleFunc("/execs/", execsHandler)

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	server := &http.Server{
		Addr:      port,
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	log.Printf("Server is running on port: %s", port)

	if err := server.ListenAndServeTLS(cert, key); err != nil {
		log.Fatalf("Error starting the server: %v", err)
	}
}
