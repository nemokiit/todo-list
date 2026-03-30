FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o todo-app ./cmd/todo-app/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/todo-app .
COPY --from=builder /app/config ./config

CMD ["./todo-app"]