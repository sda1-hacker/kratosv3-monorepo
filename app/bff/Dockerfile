# 从仓库根目录构建：
#   docker build -f app/bff/Dockerfile -t kratos-bff:v1.0.0 .
FROM golang:1.27-alpine AS builder

ARG VERSION=v1.0.0
ARG GOPROXY=https://goproxy.cn,direct

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=${GOPROXY} \
    GOTOOLCHAIN=auto

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY api/ ./api/
COPY pkg/ ./pkg/
COPY app/bff/ ./app/bff/

RUN go build -trimpath \
    -ldflags="-s -w -X main.Version=${VERSION}" \
    -o /out/bff ./app/bff/cmd/bff

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup \
    && mkdir -p /app /data/conf /tmp/nacos/log /tmp/nacos/cache \
    && chown -R appuser:appgroup /app /data /tmp/nacos

ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /out/bff /app/bff
COPY app/bff/configs/config.yaml /data/conf/config.yaml

USER appuser

# 8000: HTTP API 网关 + /metrics + /healthz + /readyz
EXPOSE 8000
VOLUME ["/data/conf"]

ENTRYPOINT ["/app/bff"]
CMD ["-conf", "/data/conf"]
