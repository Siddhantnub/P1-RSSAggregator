package main

import (
	"database/sql"
	"testing"
	"time"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
	"github.com/google/uuid"
)

func TestDatabasePostsToPosts(t *testing.T) {
	id := uuid.New()
	feedID := uuid.New()
	now := time.Now().UTC()
	rows := []database.GetPostForUserRow{
		{
			ID: id, CreatedAt: now, UpdatedAt: now, Name: "Post",
			Description: sql.NullString{String: "Description", Valid: true},
			PublishedAt: now, Url: "https://example.com/post", FeedID: feedID,
		},
		{Name: "No description", Description: sql.NullString{String: "ignored"}},
	}

	got := databasePostsToPosts(rows)
	want := []Post{
		{
			ID: id, CreatedAt: now, UpdatedAt: now, Name: "Post",
			Description: "Description", PublishedAt: now,
			Url: "https://example.com/post", FeedID: feedID,
		},
		{Name: "No description"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d posts, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("post %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDatabasePostsToPostsEmpty(t *testing.T) {
	got := databasePostsToPosts(nil)
	if got == nil || len(got) != 0 {
		t.Fatalf("got %#v, want an empty non-nil slice", got)
	}
}
