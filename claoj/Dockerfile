# Where /app/main comes from. "builder" compiles it here (local builds). CI
# compiles it on the runner, where setup-go's cache is far cheaper than moving
# BuildKit cache mounts, and passes BIN_STAGE=prebuilt with ./main in the
# context. BuildKit builds only the stage that is used.
ARG BIN_STAGE=builder

# compare50 (plagiarism fork) stage: venv with the fork installed at /opt/compare50
FROM alpine:latest AS compare50

RUN apk add --no-cache python3

COPY plagiarism /src/compare50
RUN python3 -m venv /opt/compare50 \
 && /opt/compare50/bin/pip install --no-cache-dir /src/compare50

# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -o main .

FROM scratch AS prebuilt
COPY main /app/main

FROM ${BIN_STAGE} AS bin

# Production stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata wget python3

COPY --from=bin /app/main .

# compare50 venv for plagiarism checks (jobs.Compare50Python)
COPY --from=compare50 /opt/compare50 /opt/compare50

# Copy static files if needed
# COPY --from=builder /app/static ./static

EXPOSE 8080

ENV GIN_MODE=release

CMD ["./main"]
