package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetUserInfo(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/user/info" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   "u1",
				"name": "Araon",
			},
		})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	info, err := c.GetUserInfo(context.Background())
	if err != nil {
		t.Fatalf("get user info: %v", err)
	}
	if info == nil || info.Id == nil || *info.Id != "u1" {
		t.Fatalf("unexpected user info payload: %#v", info)
	}
}

func TestGetWorkoutCount(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/workouts/count" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"workout_count": 42})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	count, err := c.GetWorkoutCount(context.Background())
	if err != nil {
		t.Fatalf("get workout count: %v", err)
	}
	if count != 42 {
		t.Fatalf("expected 42, got %d", count)
	}
}

func TestListRoutineFolders(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/routine_folders" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"page":            1,
			"page_count":      1,
			"routine_folders": []map[string]any{{"id": 1, "title": "folder"}},
		})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	page, err := c.ListRoutineFolders(context.Background(), 1, 10)
	if err != nil {
		t.Fatalf("list routine folders: %v", err)
	}
	if len(page.RoutineFolders) != 1 {
		t.Fatalf("expected 1 routine folder, got %d", len(page.RoutineFolders))
	}
}

func TestListBodyMeasurements(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/body_measurements" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"page":              1,
			"page_count":        1,
			"body_measurements": []map[string]any{{"date": "2024-01-15", "weight_kg": 82.5}},
		})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	page, err := c.ListBodyMeasurements(context.Background(), 1, 10)
	if err != nil {
		t.Fatalf("list body measurements: %v", err)
	}
	if len(page.BodyMeasurements) != 1 {
		t.Fatalf("expected 1 body measurement, got %d", len(page.BodyMeasurements))
	}
}

func TestGetExerciseHistory(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/exercise_history/template-1" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"exercise_history": []map[string]any{
				{"exercise_template_id": "template-1", "workout_id": "w1"},
			},
		})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	entries, err := c.GetExerciseHistory(context.Background(), "template-1", &ExerciseHistoryOptions{
		StartDate: &start,
	})
	if err != nil {
		t.Fatalf("get exercise history: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 history entry, got %d", len(entries))
	}
}

func TestGetBodyMeasurement(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/body_measurements/2024-01-15" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"date": "2024-01-15", "weight_kg": 80.0})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	date := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	measurement, err := c.GetBodyMeasurement(context.Background(), date)
	if err != nil {
		t.Fatalf("get body measurement: %v", err)
	}
	if measurement.Date.Time.Format("2006-01-02") != "2024-01-15" {
		t.Fatalf("unexpected date: %s", measurement.Date.Time.Format("2006-01-02"))
	}
}

func TestListWorkoutEvents(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/workouts/events" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"page":       1,
			"page_count": 1,
			"events": []map[string]any{
				{
					"type": "deleted",
					"id":   "w1",
				},
			},
		})
	}))
	defer server.Close()

	c, err := New(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	events, err := c.ListWorkoutEvents(context.Background(), &ListWorkoutEventsOptions{
		Page:     1,
		PageSize: 10,
		Since:    "1970-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("list workout events: %v", err)
	}
	if len(events.Events) != 1 {
		t.Fatalf("expected 1 workout event, got %d", len(events.Events))
	}
}
