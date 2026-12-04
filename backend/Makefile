.PHONY: test migrate-up migrate-down run lint generate
test:
	go test ./...
migrate-up:
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$$DATABASE_URL" go tool goose -dir migrations up
migrate-down:
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$$DATABASE_URL" go tool goose -dir migrations down
run:
	go run ./cmd
lint:
	golangci-lint run
generate:
	go generate ./...
