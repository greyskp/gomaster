# Project
APP_NAME=gomaster
DB_FILE=gomaster.db
GRPC_ADDR=localhost:50051

# Firestore Emulator
EMULATOR_HOST=localhost:8080

.PHONY: help emulator run ingest query clean tidy

help:
	@echo "Available commands:"
	@echo "  make emulator   - Start Firebase Firestore emulator"
	@echo "  make run        - Run gRPC server"
	@echo "  make ingest     - Send generated shots"
	@echo "  make query      - Query match state"
	@echo "  make clean      - Remove local database"
	@echo "  make tidy       - Run go mod tidy"

emulator:
	firebase emulators:start

run:
	export FIRESTORE_EMULATOR_HOST=$(EMULATOR_HOST) && go run ./cmd/server

ingest:
	go run ./cmd/ingest

query_live:
	go run ./cmd/query

query_ingest:
	go run ./cmd/query -match match-1

live:
	go run ./cmd/live

clean:
	rm -f $(DB_FILE)

tidy:
	go mod tidy

reset:
	curl -s -X DELETE "http://localhost:8080/emulator/v1/projects/zenniz-gomaster/databases/(default)/documents"

test:
	go test ./internal/domain -v