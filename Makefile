SHELL := /bin/sh

BUILD_PATH     ?= ./build
CONFIG_PATH    ?= ./config
DATA_PATH      ?= ./data
OS             ?= linux
ARCH           ?= amd64
APP_NAME       ?= saas-dd-business
IMAGE_NAME     ?= saas-dd-business
IMAGE_REGISTRY ?= hub.v3.jiuzhoudaijiaapi.cn
DUBBO_CONFIG   := $(CONFIG_PATH)/dubbo_$(env).yaml
GIT_TAG        := $(shell git describe --tags --exact-match HEAD 2>/dev/null)
ifeq ($(env),dev)
ifneq ($(filter %-dev,$(GIT_TAG)),)
IMAGE_TAG      := $(GIT_TAG)
else
IMAGE_TAG      := $(GIT_TAG)-dev
endif
else
IMAGE_TAG      := $(GIT_TAG)
endif

.PHONY: help check-env check-image build image image-push clean tidy

help:
	@echo "Usage:"
	@echo "  make build env=dev       Build the binary and runtime files"
	@echo "  make image env=dev       Build and load a local docker image"
	@echo "  make image-push env=dev  Build and push a docker image"
	@echo "  make tidy                Run go mod tidy"
	@echo "  make clean               Remove build artifacts"

check-env:
	@[ -n "$(env)" ] || { echo "env is required (dev or prod)" >&2; exit 1; }
	@case "$(env)" in dev|prod) ;; *) echo "invalid env \"$(env)\", must be \"dev\" or \"prod\"" >&2; exit 1 ;; esac
	@[ -f "$(DUBBO_CONFIG)" ] || { echo "config file not found: $(DUBBO_CONFIG)" >&2; exit 1; }

check-image: check-env
	@[ -n "$(GIT_TAG)" ] || { echo "no git tag found at HEAD" >&2; exit 1; }
	@if [ "$(env)" = "prod" ] && printf '%s' "$(GIT_TAG)" | grep -q -- '-dev$$'; then echo "production cannot use development tag: $(GIT_TAG)" >&2; exit 1; fi

build: check-env
	@rm -rf "$(BUILD_PATH)"
	@mkdir -p "$(BUILD_PATH)/config"
	@cp "$(DUBBO_CONFIG)" "$(BUILD_PATH)/config/dubbo.yaml"
	@cp -R "$(DATA_PATH)" "$(BUILD_PATH)/data"
	@CGO_ENABLED=0 GOOS="$(OS)" GOARCH="$(ARCH)" go build -mod=readonly -trimpath -ldflags="-s -w" -o "$(BUILD_PATH)/$(APP_NAME)" .
	@printf '%s\n' '#!/bin/sh' 'for pid in $$(pidof $(APP_NAME) 2>/dev/null); do' '    kill -TERM "$$pid"' 'done' > "$(BUILD_PATH)/stop.sh"
	@chmod +x "$(BUILD_PATH)/stop.sh"

image: check-image build
	@docker buildx build --load --platform="$(OS)/$(ARCH)" -f ./Dockerfile -t "$(IMAGE_NAME):$(IMAGE_TAG)" "$(BUILD_PATH)"
	@rm -rf "$(BUILD_PATH)"

image-push: check-image build
	@docker buildx build --push --platform="$(OS)/$(ARCH)" -f ./Dockerfile -t "$(IMAGE_REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)" "$(BUILD_PATH)"
	@rm -rf "$(BUILD_PATH)"

tidy:
	@go mod tidy

clean:
	@rm -rf "$(BUILD_PATH)"
