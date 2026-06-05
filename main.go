package main

import (
	"blogAPI/database"
	"blogAPI/handlers"
	"blogAPI/middeware"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	// connect to database

	database.InitDB()

	// routes
	r := mux.NewRouter()

	// public route

	r.HandleFunc("/register", handlers.RegisterUser).Methods("POST")

	//protected routes

	protectedRouter := r.PathPrefix("/").Subrouter()
	protectedRouter.Use(middeware.AuthMiddleware)


	//start the server

	fmt.Println("server is starting")
	err := http.ListenAndServe(":8080",r)
	if err != nil{
	log.Fatal(err)
	}
}