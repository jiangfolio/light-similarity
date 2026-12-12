# light-similarity 常用命令
ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
GOPROXY ?= https://goproxy.cn,direct
export GOPROXY

APP := light-similarity
BIN_DIR := $(ROOT)/bin
BIN := $(BIN_DIR)/$(APP)

DOCKER_REG ?= registry.cn-beijing.aliyuncs.com/jiangbytecr
IMAGE ?= $(DOCKER_REG)/light-similarity
IMAGE_TAG ?= latest

.PHONY: help tidy build build-cli test test-e2e run proto docker-build docker-push

help: ## 显示可用目标
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

tidy: ## go mod tidy
	cd $(ROOT) && go mod tidy

build: ## 编译 bin/light-similarity
	cd $(ROOT) && mkdir -p $(BIN_DIR) && go build -o $(BIN) .

build-cli: ## 编译 CLI
	cd $(ROOT) && mkdir -p $(BIN_DIR) && go build -o $(BIN_DIR)/$(APP)-cli ./cmd/light-similarity

test: ## 跑单测
	cd $(ROOT) && go test ./...

test-e2e: build ## 跑端到端测试（嵌入式 NATS/etcd + 拉起服务）
	cd $(ROOT) && LIGHT_SIMILARITY_BIN=$(BIN) go test ./test/e2e/ -count=1 -timeout 200s -v

run: build ## 启动服务（etc/similarity.yaml）
	cd $(ROOT) && $(BIN) -f etc/similarity.yaml

proto: ## 重新生成 gRPC pb
	cd $(ROOT) && protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pb/similarity.proto

docker-build: ## 构建 light-similarity 镜像
	cd $(ROOT) && docker build --provenance=false --sbom=false \
		-t light-similarity:local \
		-t $(IMAGE):$(IMAGE_TAG) .

docker-push: ## 推送到阿里云仓库（需先 docker login）
	docker push $(IMAGE):$(IMAGE_TAG)
