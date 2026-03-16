FROM golang:1.23.8-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

ARG SERVICE

RUN cd services/$SERVICE && go build -o /app/$SERVICE

FROM alpine:latest

WORKDIR /root/

ARG SERVICE

ARG SERVICE_PORT

COPY --from=builder /app/.env .env

COPY --from=builder /app/$SERVICE .

RUN chmod +x /root/$SERVICE