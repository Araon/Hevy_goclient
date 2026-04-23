package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListWorkoutsSendsAPIKeyHeader(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("api-key"); got != "test-key" {
			t.Fatalf("expected api-key header %q, got %q", "test-key", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"page":       1,
			"page_count": 1,
			"workouts":   []any{},
		})
	}))
	defer server.Close()

	c, err := New(Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	if _, err := c.ListWorkouts(context.Background(), 1, 10); err != nil {
		t.Fatalf("list workouts: %v", err)
	}
}

func TestListAllWorkoutsPaginates(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		switch page {
		case "1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"page":       1,
				"page_count": 2,
				"workouts": []map[string]any{
					{"id": "w1", "title": "first"},
				},
			})
		case "2":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"page":       2,
				"page_count": 2,
				"workouts": []map[string]any{
					{"id": "w2", "title": "second"},
				},
			})
		default:
			http.Error(w, "unexpected page", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	c, err := New(Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	workouts, err := c.ListAllWorkouts(context.Background(), 1)
	if err != nil {
		t.Fatalf("list all workouts: %v", err)
	}

	if len(workouts) != 2 {
		t.Fatalf("expected 2 workouts, got %d", len(workouts))
	}
}

func TestListWorkoutsReturnsAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	c, err := New(Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	_, err = c.ListWorkouts(context.Background(), 1, 10)
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := err.(*APIError); !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
}
