# Go Builder Image
# Purely for compiling the Go application binary.
# Use this as the build stage in multi-stage Dockerfiles.
# Matches the Go version in go.mod.

FROM golang:1.25-alpine

WORKDIR /build

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /out/api ./cmd/
