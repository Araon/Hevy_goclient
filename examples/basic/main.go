package main

import (
	"context"
	"fmt"
	"log"
	"os"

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

	page, err := c.ListWorkouts(context.Background(), 1, 5)
	if err != nil {
		log.Fatalf("list workouts: %v", err)
	}

	fmt.Printf("workouts on page %d/%d: %d\n", page.Page, page.PageCount, len(page.Workouts))
}
