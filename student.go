package main

// File used to  create a sample business logic structure model
type Student struct {
	Name string `json:"name"`
}

var studentCache = make(map[int]Student)
