.PHONY: db-up db-down run test

db-up:
	docker compose up -d

db-down:
	docker compose down

run: db-up
	go run ./cmd/outsy

test:
	go test ./... -v -count=1
