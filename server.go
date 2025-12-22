package main

//Importing the built-in server module go 1.22.1 or later
import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// The Request stores all the data we need to process what the client sent
// The response writer sets up what will be returned by the server

// Function must use these parameters and returns nothing
func helloWorld(writer http.ResponseWriter, request *http.Request) {

	//To Write to a writer it is best to use the fmt package and just handle the io
	fmt.Fprintf(writer, "Hello World") // Add Hello world to the body of the response
}

func createStudent(writer http.ResponseWriter, request *http.Request) {

	var student Student
	//To decode json files use the json library
	err := json.NewDecoder(request.Body).Decode(&student)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	if student.Name == "" {
		http.Error(writer, "NAME CAN NOT BE EMPTY", http.StatusBadRequest)
		return
	}
	cacheMutex.Lock()
	studentCache[len(studentCache)+1] = student
	cacheMutex.Unlock()
	writer.WriteHeader(http.StatusAccepted)
	return
}

func getAllStudents(writer http.ResponseWriter, request *http.Request) {
	cacheMutex.Lock()
	for _, student := range studentCache {
		jsonRepresentation, err := json.Marshal(student.Name)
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

func getStudentById(writer http.ResponseWriter, request *http.Request) {
	id, err := strconv.Atoi(request.PathValue("id")) // Parse the ID given by PathValue
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	} else {
		cacheMutex.RLock()
		student, ok := studentCache[id]
		if ok {
			writer.Header().Set("Content-Type", "application/json")
			jsonRepresentation, err := json.Marshal(student.Name)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusInternalServerError)
			}
			//Another way of writing to the writer is to use the Write fucntion
			// Don't forget the header
			writer.WriteHeader(http.StatusOK)
			writer.Write(jsonRepresentation)
		} else {
			fmt.Fprintf(writer, "student not found")
		}
		cacheMutex.RUnlock()
	}
}

func deleteStudentById(writer http.ResponseWriter, request *http.Request) {
	id, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	cacheMutex.Lock()
	_, ok := studentCache[id]
	if ok {
		fmt.Fprintf(writer, "student deleted", http.StatusOK)
		delete(studentCache, id)
	} else {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
	}
	cacheMutex.Unlock()
}
