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
		return AuthError
	}

	//Get the tokens and compare
	st, err := request.Cookie("session_token")
	if st.Value == "" || loginInfo.SessionToken != st.Value || err != nil {
		return AuthError
	}
	ct := request.Header.Get("X-CSRF-Token")
	if ct == "" || loginInfo.SessionToken != ct {
		return AuthError
	}
	return nil
}
