package main

import (
	"net/http"
	"sync"
)

// To make the reading and writing thread safe we have to set up a cache mutex
var cacheMutex sync.RWMutex

func main() {
	// A multiplexer used to handle multiple requests
	mux := http.NewServeMux()
	// Registers the fucntion to a specific endpoint (do this for that)
	mux.HandleFunc("GET /", helloWorld)

	// Generic GET all request
	mux.HandleFunc("GET /allstudents", getAllStudents)

	// Generic GET student by id
	mux.HandleFunc("GET /student/{id}", getStudentById)

	//Generic POST request
	mux.HandleFunc("POST /student", createStudent)

	//Generic DELETE request
	mux.HandleFunc("DELETE /student/{id}", deleteStudentById)

	//Authentification
	mux.HandleFunc("POST /login", login)
	mux.HandleFunc("POST /logout", logout)
	mux.HandleFunc("POST /register", register)
	mux.HandleFunc("GET /protected", protected)

	println("STARTING SERVER, LISTENING TO 8080")
	//To actually run the server simply set up the root and the port
	http.ListenAndServe(":8080", mux)
}
