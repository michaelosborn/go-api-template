# Dev Image — Air (hot-reload) + Delve (debugger)
#
# Mounts source from host via volume — edits in VSCode trigger Air to
# recompile and restart via Delve on port 2345.
#
# VSCode attach config in .vscode/launch.json → "Attach to Docker (Delve)"

FROM golang:1.25-alpine

WORKDIR /app

RUN apk add --no-cache git gcc musl-dev

# Install Air for hot-reload
RUN go install github.com/air-verse/air@latest

# Install Delve for debugging
RUN go install github.com/go-delve/delve/cmd/dlv@latest

# Pre-cache Go module dependencies (invalidated when go.mod/go.sum change)
COPY go.mod go.sum ./
RUN go mod download

# App port + Delve remote debug port
EXPOSE 8090 2345

CMD ["air", "-c", ".docker/app/.air.docker.toml"]
