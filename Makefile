PROJECT_NAME := pp
PLUGIN_NAME := pp-plugin
PROTO_DIR := proto
OUT_DIR := generated


ifeq ($(GOHOSTOS), windows)
	#the `find.exe` is different from `find` in bash/shell.
	#to see https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/find.
	#changed to use git-bash.exe to run find cli or other cli friendly, caused of every developer has a Git.
	#Git_Bash= $(subst cmd\,bin\bash.exe,$(dir $(shell where git)))
	INTERNAL_PROTO_FILES=$(shell find internal -name *.proto)
	API_PROTO_FILES=$(shell find api -name *.proto)
	GENERATED_API_PROTO_FILES=$(shell find api -name *.pb.go -o -name *.pb.validate.go -o -name *.swagger.json)
else
	INTERNAL_PROTO_FILES=$(shell find internal -name *.proto)
	API_PROTO_FILES=$(shell find api -name *.proto)
	GENERATED_API_PROTO_FILES=$(shell find api -name *.pb.go -o -name *.pb.validate.go -o -name *.swagger.json)
endif

###########################################################
# 安装构建 gRPC 和 go-plugin 所需工具
###########################################################
.PHONY: init
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/hashicorp/go-plugin/protoc-gen-go-plugin@latest
	@which protoc || (echo "Please install protoc manually from: https://github.com/protocolbuffers/protobuf/releases"; exit 1)


.PHONY: api
api:
	@$(if $(GENERATED_API_PROTO_FILES), rm ${GENERATED_API_PROTO_FILES})
	protoc --proto_path=./api \
 	       --go_out=paths=source_relative:./api \
 	       --go-grpc_out=paths=source_relative:./api \
 	       --go-errors_out=paths=source_relative:./api \
	       $(API_PROTO_FILES)

.PHOHY: plugin
plugin:
	@echo ">>> Building plugin binary..."
	@go build -o bin/$(PLUGIN_NAME) ./cmd/plugin

.PHOHY: build
build:
	@echo ">>> Building host binary..."
	@go build -o bin/$(PROJECT_NAME) ./cmd/pp

.PHOHY: clean
clean:
	@echo ">>> Cleaning build and generated files..."
	@rm -rf bin $(OUT_DIR)
