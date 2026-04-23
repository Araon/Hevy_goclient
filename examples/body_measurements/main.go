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

	page, err := c.ListBodyMeasurements(context.Background(), 1, 10)
	if err != nil {
		log.Fatalf("list body measurements: %v", err)
	}
	fmt.Printf("body measurements page %d/%d: %d entries\n", page.Page, page.PageCount, len(page.BodyMeasurements))

	date := time.Now().UTC().AddDate(0, 0, -1)
	measurement, err := c.GetBodyMeasurement(context.Background(), date)
	if err != nil {
		log.Printf("no measurement for %s: %v", date.Format("2006-01-02"), err)
		return
	}

	fmt.Printf("measurement date: %s\n", measurement.Date.Time.Format("2006-01-02"))
	if measurement.WeightKg != nil {
		fmt.Printf("weight_kg: %.2f\n", *measurement.WeightKg)
	}
}
