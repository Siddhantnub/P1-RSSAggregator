package main

import (
	"fmt"
	"net/http"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/auth"
	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

// This takes one of those user-aware handlers and returns a normal http.HandlerFunc,
// which is what chi's router understands. The router can't call a function with an extra User argument,
// so the middleware bridges the gap.
func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			respondWithError(w, 403, fmt.Sprintf("Auth error: %v", err))
			return
		}

		user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("Error fetching user: %v", err))
			return
		}

		handler(w, r, user)
	}
}
