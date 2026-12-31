FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /job-service ./cmd/job-service

FROM alpine:3.24

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /job-service ./job-service

EXPOSE 8080

ENTRYPOINT ["./job-service"]