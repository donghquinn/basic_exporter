# ============ BASE ===========
FROM golang:1.27.4-alpine3.24 AS base

ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# ========= BUILDER ==========
FROM base AS builder

RUN apk update && apk upgrade && apk add --no-cache ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN go build -ldflags="-w -s -extldflags '-static'" -a -installsuffix cgo -o basic_exporter ./cmd

# ========= RUNNER ==========
FROM alpine:3.24.3 AS release

ARG USER_ID=1000
ARG GROUP_ID=1000

RUN apk update && apk upgrade && \
    apk add --no-cache ca-certificates tzdata && \
    rm -rf /var/cache/apk/*

RUN addgroup -g ${GROUP_ID} -S exporter && \
    adduser -u ${USER_ID} -S exporter -G exporter -h /home/exporter -s /sbin/nologin

WORKDIR /home/exporter

COPY --from=builder --chown=${USER_ID}:${GROUP_ID} /app/basic_exporter ./basic_exporter

USER exporter

EXPOSE 9468

CMD ["./basic_exporter"]
