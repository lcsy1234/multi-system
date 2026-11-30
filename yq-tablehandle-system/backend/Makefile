SHELL := /bin/sh

ROOT_DIR := $(shell pwd)
APP_DIR  := $(ROOT_DIR)/app/tablehandle
BIN_DIR  := $(ROOT_DIR)/bin

# boot/ 下是四个目录入口：`go build -o out ./boot/<role>` 可用；
# 多个 package main 会让包级命令（./...）报 main redeclared，因此统一排除 ./boot。
NON_BOOT_PKGS = $(shell go list ./... 2>/dev/null | grep -v '/boot$$')
BUILD_PKGS    = $(shell go list ./... 2>/dev/null | grep -v '/boot$$' | grep -v '/internal/guard$$')
ROLES = http grpc worker migrate

# Load .env for local runs when present, without requiring godotenv.
WITH_ENV = set -a; [ -f $(ROOT_DIR)/.env ] && . $(ROOT_DIR)/.env; set +a;

include hack/hack-cli.mk

.PHONY: help run grpc proto ctrl service dao dao.overwrite worker build build.role test vet fmt tidy \
        migrate-up migrate-up-one migrate-down migrate-status migrate-version migrate-create

help: ## Show available targets
	@grep -hE '^[a-zA-Z_.-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

run: ## Run the HTTP API locally (from app/tablehandle so manifest/config is found)
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/http

grpc: ## Run the gRPC API locally (:9090)
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/grpc

worker: ## Run the asynq worker locally
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/worker

proto: ## Regenerate protobuf stubs and gRPC controllers for app/tablehandle
	@$(MAKE) -C $(APP_DIR) proto

ctrl: ## Regenerate HTTP controller scaffolding for app/tablehandle
	@$(MAKE) -C $(APP_DIR) ctrl

service: ## Generate service interfaces from app/tablehandle/internal/logic
	@$(MAKE) -C $(APP_DIR) service

# gf CLI 优先用仓库内的 .gopath/bin（本地安装），找不到再退回 PATH。
GF ?= $(if $(wildcard $(CURDIR)/.gopath/bin/gf),$(CURDIR)/.gopath/bin/gf,gf)

dao: ## Generate DAO/DO/Entity then restore the baseDao shape
	@command -v $(GF) >/dev/null 2>&1 || (echo "gf CLI 未安装：make cli"; exit 1)
	@cd $(APP_DIR) && $(GF) gen dao
	@python3 hack/dao_shape.py

dao.overwrite: cli.install ## 同 dao；保留该名字兼容旧习惯（自定义模板在 v2.10.3 不生效）
	@cd $(APP_DIR) && gf gen dao
	@python3 hack/dao_shape.py

build: ## Build every role binary into bin/tablehandle-<role>
	@mkdir -p $(BIN_DIR)
	@cd $(APP_DIR) && for role in http grpc worker migrate; do \
		CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN_DIR)/tablehandle-$$role ./boot/$$role || exit 1; \
	done

build.role: ## Build one role binary: make build.role ROLE=http
	@test -n "$(ROLE)" || (echo "usage: make build.role ROLE=http|grpc|worker|migrate"; exit 1)
	@mkdir -p $(BIN_DIR)
	@cd $(APP_DIR) && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN_DIR)/tablehandle-$(ROLE) ./boot/$(ROLE)

test: ## Run unit tests（包级命令自动排除 boot/ 目录入口）
	go test $(NON_BOOT_PKGS)

check: ## 提交前守卫：角色构建 + 包编译 + vet + 仓库守卫
	@cd $(APP_DIR) && for role in $(ROLES); do \
		go build -o /dev/null ./boot/$$role || exit 1; \
	done
	go build $(BUILD_PKGS)
	go vet $(NON_BOOT_PKGS)
	cd $(APP_DIR) && go test ./internal/guard/ ./internal/dao/ -count=1

vet: ## Run go vet（包级命令自动排除 boot/）
	go vet $(NON_BOOT_PKGS)

fmt: ## Format all Go code
	gofmt -w .

tidy: ## Tidy modules
	go mod tidy

migrate-up: ## Apply all pending migrations
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/migrate -action=up

migrate-up-one: ## Apply one pending migration
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/migrate -action=up-one

migrate-down: ## Roll back the last migration
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/migrate -action=down

migrate-status: ## Show migration status
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/migrate -action=status

migrate-version: ## Show the current migration version
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/migrate -action=version

migrate-create: ## Create a migration: make migrate-create name=add_xxx
	@test -n "$(name)" || (echo "usage: make migrate-create name=add_xxx"; exit 1)
	@$(WITH_ENV) cd $(APP_DIR) && go run ./boot/migrate -action=create -name=$(name)
