// this file contains helper functions for sending JSON responses and errors, so that we don't have to repeat that code everywhere
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// w http.ResponseWriter is your channel back to the client. Whatever you write to w becomes the response
// code is the HTTP status code you want to send back, such as 200 or 404
// payload is the data you want to send as JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal JSON response %v : %v", payload, err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code) //sends the status line with the HTTP status code specified by code
	w.Write(data)       //sends the JSON bytes as the response body
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	if code > 499 {
		log.Printf("Server error: %v", message)
	}

	type errResponse struct {
		Error string `json:"error"` // this is a struct tag.
	}

	respondWithJSON(w, code, errResponse{
		Error: message,
	})
}
