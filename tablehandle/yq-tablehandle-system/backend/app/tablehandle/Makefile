ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "tablehandle"
DOCKER_NAME = "gf-tablehandle"
BUILD_PATH  = ../../bin

include ../../hack/hack-cli.mk
include ../../hack/hack.mk

# Protobuf sources follow the GoFrame layout: manifest/protobuf/<module>/<version>.
# `gf gen pb` writes api/<module>/<version>/*.pb.go and the controller scaffold.
# Generated Go files are committed, so the toolchain is only needed when the
# contract changes.
PROTO_DIR ?= manifest/protobuf
API_DIR   ?= api
CTRL_DIR  ?= internal/controller

.PHONY: proto proto.deps dao

# gf reads hack/config.yaml relative to the working directory, and the shared
# config lives at the repository root, so delegate there.
dao: ## Generate DAO/DO/Entity (runs from the repository root)
	@$(MAKE) -C ../.. dao

proto: ## Generate protobuf stubs and gRPC controller scaffold
	gf gen pb -p $(PROTO_DIR) -a $(API_DIR) -c $(CTRL_DIR)

proto.deps: ## Install protoc plugins (protoc and gf CLI must be installed separately)
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
