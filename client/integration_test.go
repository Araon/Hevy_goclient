package client

import (
	"context"
	"os"
	"testing"
)

func TestIntegrationListWorkoutsSmoke(t *testing.T) {
	apiKey := os.Getenv("HEVY_API_KEY")
	if apiKey == "" {
		t.Skip("HEVY_API_KEY not set")
	}

	c, err := New(Config{APIKey: apiKey})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	_, err = c.ListWorkouts(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("list workouts smoke test failed: %v", err)
	}
}
