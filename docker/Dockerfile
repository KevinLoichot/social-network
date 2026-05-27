FROM golang:1.24.0

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN go build -o social-network ./cmd/server

# Run the binary
CMD ["./social-network"]
