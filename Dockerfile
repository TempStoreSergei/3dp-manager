# Stage 1: Builder
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache build-base gcc

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build with CGO for SQLite
ENV CGO_ENABLED=1
RUN go build -trimpath -ldflags "-s -w" -o 3dp-manager cmd/main.go

# Stage 2: Runtime
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata bash

WORKDIR /app

COPY --from=builder /app/3dp-manager /app/3dp-manager
COPY --from=builder /app/web /app/web

VOLUME /etc/3dp-manager

EXPOSE 3000

ENV DB_PATH=/etc/3dp-manager/3dp.db
ENV WEB_PATH=/app/web
ENV PORT=3000

CMD ["/app/3dp-manager"]
