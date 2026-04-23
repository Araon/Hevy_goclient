package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Ara0n/hevy-go-client/client"
)

func main() {
	apiKey := os.Getenv("HEVY_API_KEY")
	if apiKey == "" {
		log.Fatal("HEVY_API_KEY is required")
	}

	c, err := client.New(client.Config{APIKey: apiKey})
	if err != nil {
		log.Fatalf("new client: %v", err)
	}

	since := time.Now().Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339)
	events, err := c.ListWorkoutEvents(context.Background(), &client.ListWorkoutEventsOptions{
		Page:     1,
		PageSize: 10,
		Since:    since,
	})
	if err != nil {
		log.Fatalf("list workout events: %v", err)
	}

	fmt.Printf("events page %d/%d\n", events.Page, events.PageCount)
	for i, event := range events.Events {
		fmt.Printf("%d. %#v\n", i+1, event)
	}
}
