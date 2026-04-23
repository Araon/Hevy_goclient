generate:
	go generate ./internal/gen

test:
	go test ./...

example:
	go run ./examples/basic
