package main

import "net/http"

func main() {
	// A multiplexer used to handle multiple requests
	mux := http.NewServeMux()
	// Registers the fucntion to a specific endpoint (do this for that)
	mux.HandleFunc("GET /", helloWorld)

	// Generic GET all request
	mux.HandleFunc("GET /allUsers", getAllUsers)

	// Generic GET user by id
	mux.HandleFunc("GET /user/{id}", getUserById)

	//Generic POST request
	mux.HandleFunc("POST /user", createUser)

	//Generic DELETE request
	mux.HandleFunc("DELETE /user/{id}", deleteUserById)

	println("STARTING SERVER, LISTENING TO 8080")
	//To actually run the server simply set up the root and the port
	http.ListenAndServe(":8080", mux)
}
