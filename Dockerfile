# Multi-stage Dockerfile for tracelytics-ai-runner
# Stage 1: Build Go Binary
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o ai-runner main.go

# Stage 2: Minimal Execution Image with Git CLI
FROM alpine:3.19

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/ai-runner /app/ai-runner

ENTRYPOINT ["/app/ai-runner"]
