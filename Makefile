.PHONY: all master agent cli vlicense swag master-image

.PHONY: help
help:
	@echo "Usage:"
	@echo "  make all                                                 # 构建所有组件（master、agent、cli）"
	@echo "  make master-image TOKEN=xxxx                             # 构建 Master Docker 镜像"
	@echo "  make master-image TOKEN=xxxx PUSH=1                      # 构建并推送镜像"
	@echo "  make master-image TOKEN=xxxx ARCH=amd64 TAG=v1.0 PUSH=1  # 完整示例"

all: master agent cli

REPO ?= crpi-w4le1oy1gd4wy3vu.cn-hangzhou.personal.cr.aliyuncs.com/infrawaves

GO_ARM_ENV = GOOS=linux    \
		     GOARCH=arm64  \
		     GOARM=7       \
		     CC=aarch64-linux-gnu-gcc  \
		     CXX=aarch64-linux-gnu-g++ \
		     AR=aarch64-linux-gnu-ar

FEAT ?= aidoc
OUT_DIR=output

master:
	go build -o ./aidoc-master cmd/api/main.go

# master:
# ifeq ($(ARCH),arm64)
# 	@echo "构建 arm64 版本，feat: $(FEAT)"
# 	$(GO_ARM_ENV) CGO_ENABLED=1 go build -tags $(FEAT) -o $(OUT_DIR)/venus-master cmd/main.go
# else
# 	@echo "构建 amd64 版本，feat: $(FEAT)"
# 	CGO_ENABLED=1 go build -tags $(FEAT) -o $(OUT_DIR)/venus-master cmd/main.go
# endif
# 	@echo "venus-master 构建完成 > output/venus-master"

# agent:
# ifeq ($(ARCH),arm64)
# 	@echo "构建 arm64 版本，feat: $(FEAT)"
# 	$(GO_ARM_ENV) CGO_ENABLED=1 go build -tags $(FEAT) -o $(OUT_DIR)/venus-agent cmd/agent/main.go
# else
# 	@echo "构建 amd64 版本，feat: $(FEAT)"
# 	CGO_ENABLED=1 go build -tags $(FEAT) -o $(OUT_DIR)/venus-agent cmd/agent/main.go
# endif
# 	@echo "venus-agent 构建完成 > output/venus-agent"

# cli:
# ifeq ($(ARCH),arm64)
# 	@echo "构建 arm64 版本，feat: $(FEAT)"
# 	$(GO_ARM_ENV) go build -tags $(FEAT) -o $(OUT_DIR)/venuscli cmd/cli/main.go
# else
# 	@echo "构建 amd64 版本，feat: $(FEAT)"
# 	go build -tags $(FEAT) -o $(OUT_DIR)/venuscli cmd/cli/main.go
# endif
# 	@echo "venuscli 构建完成 > output/venuscli"

# vlicense:
# ifeq ($(ARCH),arm64)
# 	@echo "构建 arm64 版本，feat: $(FEAT)"
# 	$(GO_ARM_ENV) go build -tags $(FEAT) -o $(OUT_DIR)/vlicense cmd/license/main.go
# else
# 	@echo "构建 amd64 版本，feat: $(FEAT)"
# 	go build -tags $(FEAT) -o $(OUT_DIR)/vlicense cmd/license/main.go
# endif
# 	@echo "venuscli 构建完成 > output/vlicense"

# swag:
# 	swag init -g cmd/main.go --parseDependency --parseInternal



TAG  ?= latest
ARCH ?= amd64
# 构建 master 镜像（支持选择架构）
# ARCH  - amd64/arm64
# FEAT  - 版本特性，venus -默认，unicom -联通
# REPO  - 镜像仓库，默认阿里云
# TAG   - 镜像标签，venus-master: 后面的部分，默认 latest
# TOKEN - （必须）
# PUSH  - 为 1 表示上传镜像，默认为 0
master-image:
	@echo "构建 master 镜像，架构 $(ARCH)，版本 $(FEAT)，标签 $(TAG)"
	docker buildx build --load --platform=linux/$(ARCH) -t aidoc-master_$(ARCH):$(TAG) -f scripts/docker/Dockerfile \
	--build-arg FEAT=$(FEAT) --build-arg ARCH=$(ARCH) .
	@echo "master 镜像构建完成 > aidoc-master_$(ARCH):$(TAG)"
