# 从仓库根目录构建：
#   docker build -f app/todo/Dockerfile -t kratos-todo:v1.0.0 .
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
COPY app/todo/ ./app/todo/

RUN go build -trimpath \
    -ldflags="-s -w -X main.Version=${VERSION}" \
    -o /out/todo ./app/todo/cmd/todo

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup \
    && mkdir -p /app /data/conf /tmp/nacos/log /tmp/nacos/cache \
    && chown -R appuser:appgroup /app /data /tmp/nacos

ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /out/todo /app/todo
COPY app/todo/configs/config.yaml /data/conf/config.yaml

USER appuser

# 9002: gRPC 服务端口 | 9102: /metrics, /healthz, /readyz 运维探针端口
EXPOSE 9002 9102
VOLUME ["/data/conf"]

ENTRYPOINT ["/app/todo"]
CMD ["-conf", "/data/conf"]
