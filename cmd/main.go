package main

import (
	"ecommerce/db"
	"ecommerce/repository"
	"fmt"
	"log"
	"net/http"
)

type server struct {
	address string
}

func main() {
	fmt.Println("Hello World")
	dsn := "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable"
	conn, err := db.NewDatabase(dsn)
	if err != nil {
		log.Fatal("error connecting to database", err)
	}
	defer conn.Close()
	log.Println("Connected to database")
	database := conn.GetDB()
	repository.NewOrderStore(database)
	repository.NewOrderItemStore(database)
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
