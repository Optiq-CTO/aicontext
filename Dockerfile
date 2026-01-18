FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install protoc dependencies if needed (though we usually generate outside)
# RUN apk add --no-cache protoc protobuf-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o server ./cmd/server

FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/server .

# Create the context directory
RUN mkdir -p /app/user-context

EXPOSE 50057

CMD ["./server"]
