FROM golang:1.26-alpine

WORKDIR /app

# Install dependencies
RUN apk add --no-cache gcc musl-dev git curl bash

# Install air for hot reload
RUN go install github.com/air-verse/air@v1.52.3

# Install Atlas CLI
RUN curl -sSf https://atlasgo.sh | sh

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Expose port
EXPOSE 8080

CMD ["sh", "-c", "atlas migrate apply --env local && air -c .air.toml"]