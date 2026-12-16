# 从仓库根目录构建：
#   docker build -f app/iam/Dockerfile -t kratos-iam:v1.0.0 .
FROM golang:1.27-alpine AS builder

ARG VERSION=v1.0.0
ARG GOPROXY=https://goproxy.cn,direct

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=${GOPROXY} \
    GOTOOLCHAIN=auto

WORKDIR /src

# 先拷贝依赖清单以充分利用 Docker 分层缓存
COPY go.mod go.sum ./
RUN go mod download

COPY api/ ./api/
COPY pkg/ ./pkg/
COPY app/iam/ ./app/iam/

RUN go build -trimpath \
    -ldflags="-s -w -X main.Version=${VERSION}" \
    -o /out/iam ./app/iam/cmd/iam

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup \
    && mkdir -p /app /data/conf /tmp/nacos/log /tmp/nacos/cache \
    && chown -R appuser:appgroup /app /data /tmp/nacos

ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /out/iam /app/iam
COPY app/iam/configs/config.yaml /data/conf/config.yaml

USER appuser

# 9000: gRPC 服务端口 | 9100: /metrics, /healthz, /readyz 运维探针端口
EXPOSE 9000 9100
VOLUME ["/data/conf"]

ENTRYPOINT ["/app/iam"]
CMD ["-conf", "/data/conf"]
