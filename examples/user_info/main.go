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

	info, err := c.GetUserInfo(context.Background())
	if err != nil {
		log.Fatalf("get user info: %v", err)
	}
	if info == nil {
		log.Fatal("no user info returned")
	}

	fmt.Printf("user id: %s\n", valueOrEmpty(info.Id))
	fmt.Printf("name: %s\n", valueOrEmpty(info.Name))
	fmt.Printf("profile: %s\n", valueOrEmpty(info.Url))
}

func valueOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
