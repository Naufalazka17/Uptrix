# Stage 1: Build binary
FROM golang:1.23-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/uptrix-api ./cmd/api

# Stage 2: Minimal runtime image
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget \
    && addgroup -S uptrix \
    && adduser -S uptrix -G uptrix

WORKDIR /app

COPY --from=builder /out/uptrix-api /app/uptrix-api

USER uptrix

EXPOSE 8080

ENTRYPOINT ["/app/uptrix-api"]
