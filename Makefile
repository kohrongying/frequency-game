.PHONY: run build web-dev web-build web-lint test test-rules test-api test-game emulators docker-build fmt fmt-check vet

run:
	cd apps/api && . ./.env.local && go run .

build:
	cd apps/api && go build -o bin/frequency-api .

web-dev:
	cd apps/web && npm run dev

web-build:
	cd apps/web && npm run build

web-lint:
	cd apps/web && npm run lint

test:
	cd apps/api && go test ./...

# The Firebase tests below and emulators need Java 21 or later .
test-rules:
	cd firebase && npm test

test-api:
	cd firebase && npm run test:api

# Also needs Google Chrome.
test-game: build
	cd firebase && npm run test:game

emulators:
	cd firebase && npm run emulators

docker-build:
	cd apps/api && docker build -t frequency-api .

fmt:
	cd apps/api && go fmt ./...

fmt-check:
	cd apps/api && test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

vet:
	cd apps/api && go vet ./...
