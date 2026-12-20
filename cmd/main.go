package main

import (
	"fmt"
	"log"
	"net/http"
)

type server struct {
	address string
}

func main() {
	fmt.Println("Hello World")
	srv := server{
		address: ":8080",
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", getUserHandler)

	log.Println("Starting server on", srv.address)
	http.ListenAndServe(srv.address, mux)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {

}
