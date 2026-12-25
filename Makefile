.PHONY: start build test acceptance lint singleuse mock vet docker-build docker-up docker-down docker-logs

start:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test -race ./...

# 從外部驅動組裝好的程式；只需要 Go，不需要交易服務。
acceptance:
	go test -tags acceptance ./test/acceptance -count=1

lint:
	golangci-lint run

# 找出只被一處使用的 private function / method。
singleuse:
	go run ./tools/singleuse

mock:
	go run github.com/vektra/mockery/v3@v3.9.2

vet:
	go vet ./...

docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f
