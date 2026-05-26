FROM golang:1.25.8-alpine AS builder

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/api

FROM alpine:3.21

COPY --from=builder /app/server /server

ENTRYPOINT ["/server"]
