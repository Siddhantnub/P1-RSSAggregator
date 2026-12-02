// is a test endpoint, that returns an error , so we can check the error handling mechanism
package main

import "net/http"

func handlerError(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, 400, "Something went wrong")
}

//w is where you write the response
//r is the incoming request from the client
