# https://just.systems

start:
    docker compose up  --build

stop:
    docker compose down

test:
    @go test -v ./...

lint:
    @golangci-lint run

format:
    @gofmt -s -w .  