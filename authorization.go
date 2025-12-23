package main

import (
	"errors"
	"net/http"
)

var AuthError = errors.New("Unauthorized")

func Authorize(request *http.Request) error {
	username := request.FormValue("username")
	loginInfo, ok := users[username]
	if !ok {
		println("USER NOT FOUND")
		return AuthError
	}

	//Get the tokens and compare
	st, err := request.Cookie("session_token")
	if st.Value == "" || loginInfo.SessionToken != st.Value || err != nil {
		println("SESSION TOKEN MISMATCH")
		return AuthError
	}

	ct := request.Header.Get("X-CSRF-Token")
	if ct == "" || loginInfo.CSRFToken != ct {
		println("CSRF TOKEN MISMATCH " + ct)
		return AuthError
	}
	return nil
}

type pathFunction func(http.ResponseWriter, *http.Request)

func AuthorizationWrapper(next http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if err := Authorize(request); err != nil {
			http.Error(writer, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(writer, request)
	}
}
