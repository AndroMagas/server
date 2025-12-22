package main

//Importing the built-in server module go 1.22.1 or later
import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

type User struct {
	Name string `json:"name"`
}

var userCache = make(map[int]User)

// To make the reading and writing thread safe we have to set up a cache mutex
var cacheMutex sync.RWMutex

// The Request stores all the data we need to process what the client sent
// The response writer sets up what will be returned by the server

// Function must use these parameters and returns nothing
func helloWorld(writer http.ResponseWriter, request *http.Request) {

	//To Write to a writer it is best to use the fmt package and just handle the io
	fmt.Fprintf(writer, "Hello World") // Add Hello world to the body of the response
}

func createUser(writer http.ResponseWriter, request *http.Request) {
	var user User
	//To decode json files use the json library
	err := json.NewDecoder(request.Body).Decode(&user)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	if user.Name == "" {
		http.Error(writer, "NAME CAN NOT BE EMPTY", http.StatusBadRequest)
		return
	}
	cacheMutex.Lock()
	userCache[len(userCache)+1] = user
	cacheMutex.Unlock()
	writer.WriteHeader(http.StatusAccepted)
	return
}

func getAllUsers(writer http.ResponseWriter, request *http.Request) {
	cacheMutex.Lock()
	for _, user := range userCache {
		jsonRepresentation, err := json.Marshal(user.Name)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
		}
		//Another way of writing to the writer is to use the Write fucntion
		// Don't forget the header
		writer.WriteHeader(http.StatusOK)
		writer.Write(jsonRepresentation)
	}
	cacheMutex.Unlock()
}

func getUserById(writer http.ResponseWriter, request *http.Request) {
	id, err := strconv.Atoi(request.PathValue("id")) // Parse the ID given by PathValue
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	} else {
		cacheMutex.RLock()
		user, ok := userCache[id]
		if ok {
			writer.Header().Set("Content-Type", "application/json")
			jsonRepresentation, err := json.Marshal(user.Name)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusInternalServerError)
			}
			//Another way of writing to the writer is to use the Write fucntion
			// Don't forget the header
			writer.WriteHeader(http.StatusOK)
			writer.Write(jsonRepresentation)
		} else {
			fmt.Fprintf(writer, "User not found")
		}
		cacheMutex.RUnlock()
	}
}

func deleteUserById(writer http.ResponseWriter, request *http.Request) {
	id, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	cacheMutex.Lock()
	_, ok := userCache[id]
	if ok {
		fmt.Fprintf(writer, "User deleted", http.StatusOK)
		delete(userCache, id)
	} else {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
	}
	cacheMutex.Unlock()
}

func deferredLocking(handlingFunction func()) {
	cacheMutex.Lock()
	handlingFunction()
	defer cacheMutex.Unlock()
}
