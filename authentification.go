package main

import (
	"fmt"
	"net/http"
	"time"
)

var users = map[string]Login{}

type Login struct {
	SessionToken   string
	HashedPassword string
	CSRFToken      string
}

func login(writer http.ResponseWriter, request *http.Request) {
	//Verify if user is registered
	//If yes, create a session tokan and CSRFToken
	username := request.FormValue("username")
	password := request.FormValue("password")
	loginInfo, ok := users[username]
	if !ok {
		http.Error(writer, "USERNAME OR PASSWORD IS INVALID", http.StatusBadRequest)
		return
	}
	var isValidLogin = checkPassowrdHash(password, loginInfo.HashedPassword)
	if !isValidLogin {
		http.Error(writer, "USERNAME OR PASSWORD IS INVALID", http.StatusBadRequest)
		return
	}
	// Generate a session token and send it to the client
	sessionToken := generateSessionToken(32)
	http.SetCookie(writer, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
	})
	//store the session token
	loginInfo.SessionToken = sessionToken
	CSRFToken := generateCSRFToken(32)
	http.SetCookie(writer, &http.Cookie{
		Name:     "CSRF_token",
		Value:    CSRFToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false,
	})
	//store the CSRF token
	loginInfo.CSRFToken = CSRFToken

	users[username] = loginInfo // set the newly added login information into the database
	fmt.Fprintln(writer, "User sucessufully logged in")
}
func logout(writer http.ResponseWriter, request *http.Request) {
	if err := Authorize(request); err != nil {
		er := http.StatusUnauthorized
		http.Error(writer, "Unauthorized", er)
		return
	}
	http.SetCookie(writer, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: true,
	})

	http.SetCookie(writer, &http.Cookie{
		Name:     "CSRF_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: false,
	})

	//Remove the session of the user from the database
	username := request.FormValue("username")
	loginInfo, _ := users[username]
	loginInfo.SessionToken = ""
	loginInfo.CSRFToken = ""
	users[username] = loginInfo
	fmt.Fprintln(writer, "Logged out successfully")
}

// Function assumes https for the secure transfer of the password
func register(writer http.ResponseWriter, request *http.Request) {
	username := request.FormValue("username")
	password := request.FormValue("password")
	// verify values
	if len(username) > 100 {
		http.Error(writer, "USERNAME TOO LONG", http.StatusBadRequest)
		return
	}
	if len(password) < 8 {
		http.Error(writer, "PASSWORD TOO SHORT", http.StatusBadRequest)
		return
	}

	//check if user already exists
	_, ok := users[username]
	if !ok {
		http.Error(writer, "USERNAME ALREADY IN USE", http.StatusBadRequest)
		return
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		http.Error(writer, "SOMETHING WENT WRONG, PLEASE TRY AGAIN", http.StatusBadRequest)
		return
	}
	// Use the hash function and store a user into the users map
	users[username] = Login{
		HashedPassword: hashedPassword,
		SessionToken:   "", // leave empty until user logs in
		CSRFToken:      "",
	}
	writer.WriteHeader(http.StatusCreated)
	fmt.Fprintf(writer, "USER CREATED SUCESSFULLY")
}

func protected(writer http.ResponseWriter, request *http.Request) {
	if err := Authorize(request); err != nil {
		er := http.StatusUnauthorized
		http.Error(writer, "Unauthorized", er)
		return
	}
	fmt.Fprintln(writer, "WELCOME")
}
