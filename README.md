# hevy-go-client

Go client for the [Hevy API](https://api.hevyapp.com/docs/#/), generated from a pinned OpenAPI spec and wrapped with an ergonomic SDK for common workflows.

## Features

- Generated OpenAPI client and models in `internal/gen`.
- Higher-level wrapper in `client` with:
  - API key auth injection (`api-key` header)
  - timeout and retry defaults
  - pagination helpers for core resources
- Core v1 wrappers:
  - workouts
  - routines
  - exercise templates
  - body measurements
  - exercise history
  - routine folders
  - user info

## Install

```bash
go get github.com/Ara0n/hevy-go-client
```

## Quick Start

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/Ara0n/hevy-go-client/client"
)

func main() {
	c, err := client.New(client.Config{
		APIKey: os.Getenv("HEVY_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	workouts, err := c.ListAllWorkouts(context.Background(), 10)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("fetched %d workouts", len(workouts))
}
```

More runnable examples:

- `go run ./examples/basic`
- `go run ./examples/user_info`
- `go run ./examples/workout_events`
- `go run ./examples/body_measurements`

## Configuration

`client.Config` options:

- `APIKey` (required)
- `BaseURL` (default: `https://api.hevyapp.com`)
- `HTTPClient` (optional custom client)
- `Timeout` (default: `15s` when using default client)
- `MaxRetries` (default: `2` when using default client)

## Generation Workflow

Pinned OpenAPI source:

- `api/hevy-openapi.json`

Generator config:

- `api/oapi-codegen.yaml`

Regenerate:

```bash
make generate
```

This runs `go generate ./internal/gen` which executes `oapi-codegen` and updates:

- `internal/gen/hevy.gen.go`

## Tests

Run all tests:

```bash
make test
```

Integration smoke test:

- `client/integration_test.go` is env-gated.
- Set `HEVY_API_KEY` to enable live API smoke validation.

## Endpoint Coverage (v1)


| Resource           | Supported operations                |
| ------------------ | ----------------------------------- |
| Workouts           | list, list-all, get, create, update, count, events |
| Routines           | list, list-all, get, create, update |
| Exercise templates | list, list-all, get, create         |
| Body measurements  | list, list-all, get-by-date, create, update-by-date |
| Exercise history   | get-by-exercise-template            |
| Routine folders    | list, list-all, get, create         |
| User info          | get                                 |


