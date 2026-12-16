VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")

.PHONY: init api config ent wire vet test build-iam build-bff build-todo build-view build docker-iam docker-bff docker-todo docker-view help

# 安装代码生成工具（wire / buf）
init:
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/bufbuild/buf/cmd/buf@latest

# 生成 api/ 下全部 Protobuf、HTTP/gRPC 桩代码与 openapi.yaml
api:
	buf generate --template buf.gen.yaml

# 生成全部微服务的 internal/conf/conf.pb.go
config:
	cd app/iam && make config
	cd app/bff && make config
	cd app/todo && make config

# 重新生成全部 Ent ORM 代码
ent:
	go generate ./app/iam/internal/data/ent
	go generate ./app/todo/internal/data/ent

# 重新生成全部微服务的 Wire 依赖注入代码
wire:
	wire ./app/iam/cmd/iam ./app/bff/cmd/bff ./app/todo/cmd/todo

# 静态检查（go vet）
vet:
	go vet ./...

# 运行全仓后端单元测试
test:
	go test -v ./...

# 编译 IAM 二进制到 bin/iam
build-iam:
	mkdir -p bin && go build -trimpath -ldflags "-s -w -X main.Version=$(VERSION)" -o ./bin/iam ./app/iam/cmd/iam

# 编译 BFF 二进制到 bin/bff
build-bff:
	mkdir -p bin && go build -trimpath -ldflags "-s -w -X main.Version=$(VERSION)" -o ./bin/bff ./app/bff/cmd/bff

# 编译 Todo 模板服务二进制到 bin/todo
build-todo:
	mkdir -p bin && go build -trimpath -ldflags "-s -w -X main.Version=$(VERSION)" -o ./bin/todo ./app/todo/cmd/todo

# 前端类型检查与生产构建（view/dist）
build-view:
	cd view && npm run build

# 全栈构建（IAM + BFF + Todo + View）
build: build-iam build-bff build-todo build-view

# 构建生产 Docker 镜像
docker-iam:
	docker build --build-arg VERSION=$(VERSION) -f app/iam/Dockerfile -t kratos-iam:$(VERSION) .

docker-bff:
	docker build --build-arg VERSION=$(VERSION) -f app/bff/Dockerfile -t kratos-bff:$(VERSION) .

docker-todo:
	docker build --build-arg VERSION=$(VERSION) -f app/todo/Dockerfile -t kratos-todo:$(VERSION) .

docker-view:
	docker build -f view/Dockerfile -t kratos-view:$(VERSION) ./view

# 显示全部可用命令
help:
	@echo ''
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
		helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "  \033[36m%-18s\033[0m %s\n", helpCommand, helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
