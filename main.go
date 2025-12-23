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
	mux.HandleFunc("GET /", HelloWorld)

	// Generic GET all request
	mux.HandleFunc("GET /allstudents", AuthorizationWrapper(GetAllStudents))

	// Generic GET student by id
	mux.HandleFunc("GET /student/{id}", AuthorizationWrapper(GetStudentById))

	//Generic POST request
	mux.HandleFunc("POST /student", AuthorizationWrapper(CreateStudent))

	//Generic DELETE request
	mux.HandleFunc("DELETE /student/{id}", AuthorizationWrapper(DeleteStudentById))

	//Authentification
	mux.HandleFunc("POST /login", Login)
	mux.HandleFunc("POST /logout", Logout)
	mux.HandleFunc("POST /register", Register)
	mux.HandleFunc("POST /protected", Protected)

	println("STARTING SERVER, LISTENING TO 8080")
	//To actually run the server simply set up the root and the port
	http.ListenAndServe(":8080", mux)
}
