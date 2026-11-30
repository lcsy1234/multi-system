.DEFAULT_GOAL := build

# App Makefiles must set ROOT_DIR and BUILD_PATH before including this file.
BUILD_PATH ?= ./bin
TAG        ?= $(shell git rev-parse --short HEAD)

# Build the application binaries. Each role has its own single-file entry under
# boot/<role>/main.go so roles can be released independently.
ROLES ?= http grpc worker migrate

.PHONY: build
build: cli.install
	@for role in $(ROLES); do \
		gf build boot/$$role -n tablehandle-$$role -p $(BUILD_PATH) -ew || exit 1; \
	done

# Run a sub-command locally (GoFrame gf run watches files and rebuilds).
.PHONY: run.http run.grpc run.worker run.migrate run
run.http: cli.install
	@gf run boot/http

run.grpc: cli.install
	@gf run boot/grpc

run.worker: cli.install
	@gf run boot/worker

run.migrate: cli.install
	@gf run boot/migrate --args "-action=up"

run: run.http

# Parse api and generate controller/sdk.
.PHONY: ctrl
ctrl: cli.install
	@gf gen ctrl

# Generate Go files for Service.
.PHONY: service
service: cli.install
	@gf gen service

# Parse current project go files and generate enums go file.
.PHONY: enums
enums: cli.install
	@gf gen enums
