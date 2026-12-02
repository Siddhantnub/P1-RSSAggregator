// this is just a simple "is the server aive?" endpoint
package main

import "net/http"

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, 200, struct{}{})
}

//w is where you write the response
//r is the incoming request from the client
