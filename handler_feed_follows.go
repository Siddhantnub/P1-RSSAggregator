// this is the handler for creating a new user. it reads the JSON from the request body, calls the database, and sends back the new user
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// apiConfig holds things the handlers need access to, and this makes the below, a method on apiConfig so it can use those resources.
func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	//r *http.Request is the incoming request. It contains everything the client sent you:

	//r.Body: the data they sent (like the JSON)
	//r.URL: the address they hit
	//r.Method: GET, POST, etc.
	//r.Header: extra info like content type

	//The * means it's a pointer, so Go passes the original request around instead of copying it. You don't need to worry about that now. Just read it as "the request."

	//w http.ResponseWriter is how you send the reply. You write into it, and whatever you write goes back to the client:

	type parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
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

	feedFollow, err := apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    params.FeedID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating feed follow: %v", err))
		return
	}

	respondWithJSON(w, 201, databaseFeedFollowToFeedFollow(feedFollow))
}

// apiConfig holds things the handlers need access to, and this makes the below, a method on apiConfig so it can use those resources.
func (apiCfg *apiConfig) handlerGetFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {

	feedFollows, err := apiCfg.DB.GetFeedFollows(r.Context(), user.ID)

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error getting feed follows: %v", err))
		return
	}

	respondWithJSON(w, 200, databaseFeedFollowsToFeedFollows(feedFollows))
}

// apiConfig holds things the handlers need access to, and this makes the below, a method on apiConfig so it can use those resources.
func (apiCfg *apiConfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowIDStr := chi.URLParam(r, "feedFollowID")
	feedFollowID, err := uuid.Parse(feedFollowIDStr)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Invalid feed follow ID: %v", err))
		return
	}

	err = apiCfg.DB.DeleteFeedFollow(r.Context(), database.DeleteFeedFollowParams{
		ID:     feedFollowID,
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error deleting feed follow: %v", err))
		return
	}

	respondWithJSON(w, 200, map[string]string{"status": "deleted"})
}
