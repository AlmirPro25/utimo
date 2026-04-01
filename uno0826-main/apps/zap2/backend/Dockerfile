FROM golang:1.23-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main cmd/api/main.go

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates wget

COPY --from=builder /app/main /app/main

EXPOSE 8080
CMD ["/app/main"]
