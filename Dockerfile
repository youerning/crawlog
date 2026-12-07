# syntax=docker/dockerfile:1

FROM node:26-alpine AS web
WORKDIR /src/web
RUN npm install -g pnpm@10
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/crawlog ./cmd/crawlog

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 crawlog \
    && mkdir -p /data \
    && chown crawlog:crawlog /data
COPY --from=build /out/crawlog /crawlog
COPY examples/crawlog.yaml /etc/crawlog/crawlog.yaml
ENV CRAWLOG_DATA_DIR=/data \
    CRAWLOG_LISTEN=0.0.0.0:8080
USER crawlog
WORKDIR /data
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["/crawlog"]
CMD ["serve", "-config", "/etc/crawlog/crawlog.yaml"]
