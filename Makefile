# 主Makefile

.PHONY: all build run clean test ebpf

all: build

build:
	@echo "Building fake-kernel..."
	go build -o bin/fake-kernel main.go
	@echo "Build completed!"

run:
	@echo "Running fake-kernel..."
	sudo ./bin/fake-kernel

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	@echo "Clean completed!"

test:
	@echo "Running tests..."
	go test ./...

ebpf:
	@echo "Building eBPF programs..."
	@(cd internal/interceptor && $(MAKE) all)

.PHONY: generate-ebpf
generate-ebpf:
	@echo "Generating eBPF Go bindings..."
	cd internal/interceptor && go generate ./...