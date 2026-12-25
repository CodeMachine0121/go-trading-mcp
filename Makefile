.PHONY: start build test acceptance mock vet docker-build docker-up docker-down docker-logs

start:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

# 從外部驅動組裝好的程式；只需要 Go，不需要交易服務。
acceptance:
	go test -tags acceptance ./test/acceptance -count=1

mock:
	go generate ./...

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
