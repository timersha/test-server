FROM golang:1.26-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

ENV GOPROXY=https://proxy.golang.org,direct
RUN go install github.com/swaggo/swag/cmd/swag@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN swag init --parseInternal -g cmd/main.go

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /stackbridge cmd/main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /stackbridge /app/stackbridge
COPY --from=builder /app/go.mod /app/go.mod
COPY --from=builder /app/docs /app/docs

RUN mkdir -p /app/config
COPY --from=builder /app/config/config.yaml /app/config/config.yaml

RUN mkdir -p /app/cmd
COPY --from=builder /app/cmd/migrations /app/cmd/migrations

EXPOSE 8080
ENTRYPOINT ["/app/stackbridge"]
