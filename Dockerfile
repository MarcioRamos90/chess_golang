# Start from a small, secure base image
FROM golang:1.23-alpine

# Set working directory
WORKDIR /app

# Copy go mod and sum files
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN go build -o chess-server .

# Expose port 8080
EXPOSE 8080

# Command to run the executable
CMD ["./chess-server"]
