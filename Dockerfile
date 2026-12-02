FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod *.go ./
RUN go build -0 boltlite-server .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/boltlite-server .
EXPOSE 8080
CMD {"./boltlite.server"}