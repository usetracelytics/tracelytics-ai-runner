# Tracelytics AI runner: one-shot job per issue (MODE=rca | remediation), started as a Kubernetes Job.
# Build: docker build -t tracelytics-ai-runner .

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ai-runner .

# git is needed to clone the target repository and push remediation branches.
FROM alpine:3.22
RUN apk add --no-cache git ca-certificates tzdata \
 && adduser -D -u 10001 -h /home/runner runner
COPY --from=build /out/ai-runner /usr/local/bin/ai-runner
USER 10001:10001
WORKDIR /home/runner
ENTRYPOINT ["/usr/local/bin/ai-runner"]
