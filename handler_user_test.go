package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
	"github.com/google/uuid"
)

type postsQueryRecorder struct {
	args []interface{}
}

func (db *postsQueryRecorder) ExecContext(context.Context, string, ...interface{}) (sql.Result, error) {
	panic("unexpected ExecContext")
}

func (db *postsQueryRecorder) PrepareContext(context.Context, string) (*sql.Stmt, error) {
	panic("unexpected PrepareContext")
}

func (db *postsQueryRecorder) QueryContext(_ context.Context, _ string, args ...interface{}) (*sql.Rows, error) {
	db.args = args
	return nil, errors.New("test database error")
}

func (db *postsQueryRecorder) QueryRowContext(context.Context, string, ...interface{}) *sql.Row {
	panic("unexpected QueryRowContext")
}

func TestHandlerGetPostsForUserLimit(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantLimit int32
		wantQuery bool
	}{
		{name: "default", wantLimit: 10, wantQuery: true},
		{name: "custom", query: "?limit=25", wantLimit: 25, wantQuery: true},
		{name: "maximum int32", query: "?limit=2147483647", wantLimit: 2147483647, wantQuery: true},
		{name: "empty", query: "?limit="},
		{name: "non-numeric", query: "?limit=abc"},
		{name: "zero", query: "?limit=0"},
		{name: "negative", query: "?limit=-1"},
		{name: "overflow", query: "?limit=2147483648"},
		{name: "repeated", query: "?limit=1&limit=2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &postsQueryRecorder{}
			cfg := apiConfig{DB: database.New(db)}
			user := database.User{ID: uuid.New()}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/v1/posts"+tt.query, nil)

			cfg.handlerGetPostsForUser(recorder, request, user)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if !tt.wantQuery {
				if db.args != nil {
					t.Fatalf("unexpected database query with args %v", db.args)
				}
				if !strings.Contains(recorder.Body.String(), "limit must be a single positive integer") {
					t.Fatalf("unexpected response: %s", recorder.Body.String())
				}
				return
			}
			if len(db.args) != 2 || db.args[0] != user.ID || db.args[1] != tt.wantLimit {
				t.Fatalf("query args = %v, want [%v %v]", db.args, user.ID, tt.wantLimit)
			}
			if !strings.Contains(recorder.Body.String(), "test database error") {
				t.Fatalf("unexpected response: %s", recorder.Body.String())
			}
		})
	}
}
