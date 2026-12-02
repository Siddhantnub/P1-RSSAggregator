// this is the handler for creating a new user. it reads the JSON from the request body, calls the database, and sends back the new user
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
	"github.com/google/uuid"
)

// apiConfig holds things the handlers need access to, and this makes the below, a method on apiConfig so it can use those resources.
func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	//r *http.Request is the incoming request. It contains everything the client sent you:

	//r.Body: the data they sent (like the JSON)
	//r.URL: the address they hit
	//r.Method: GET, POST, etc.
	//r.Header: extra info like content type

	//The * means it's a pointer, so Go passes the original request around instead of copying it. You don't need to worry about that now. Just read it as "the request."

	//w http.ResponseWriter is how you send the reply. You write into it, and whatever you write goes back to the client:

	type parameters struct {
		Name string `json:"name"`
	}
	//The tag `json:"name"` links the JSON key "name" to the Go field Name.
	//when someone sends JSON like {"name": "Alice"}, go cannot use it directly. we need to convert into a go value. this conversion, is called decoding(or unmarshalling)

	decoder := json.NewDecoder(r.Body)
	//A decoder is a tool that knows how to read JSON text and turn it into Go values

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing the JSON :%v", err))
		return
	}

	//BASICALLY : This block, till here, takes JSON text from the request and converts it into a Go struct you can use.
	//After this block, you can use params.Name in the rest of the handler

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      params.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating user: %v", err))
		return
	}

	respondWithJSON(w, 201, databaseUserToUser(user))
}

//w is where you write the response
//r is the incoming request from the client

// The main purpose of this function of this is to let a client to identify itself, an get back its own record, using the API key

func (apiCfg *apiConfig) handlerGetUser(w http.ResponseWriter, r *http.Request, user database.User) {
	respondWithJSON(w, 200, databaseUserToUser(user))
}

func (apiCfg *apiConfig) handlerGetPostsForUser(w http.ResponseWriter, r *http.Request, user database.User) {
	var limit int32 = 10
	if values, ok := r.URL.Query()["limit"]; ok {
		if len(values) != 1 {
			respondWithError(w, http.StatusBadRequest, "limit must be a single positive integer")
			return
		}
		parsedLimit, err := strconv.ParseInt(values[0], 10, 32)
		if err != nil || parsedLimit <= 0 {
			respondWithError(w, http.StatusBadRequest, "limit must be a single positive integer")
			return
		}
		limit = int32(parsedLimit)
	}

	posts, err := apiCfg.DB.GetPostForUser(r.Context(), database.GetPostForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error fetching posts for user: %v", err))
		return
	}
	respondWithJSON(w, 200, databasePostsToPosts(posts))
}
