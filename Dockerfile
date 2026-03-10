# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/tg-rss ./cmd/server

FROM alpine:3.22
WORKDIR /app

RUN adduser -D -u 10001 appuser
USER appuser

COPY --from=build /out/tg-rss /app/tg-rss

EXPOSE 8080
ENTRYPOINT ["/app/tg-rss"]
