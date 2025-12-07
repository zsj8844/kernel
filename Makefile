# 构建和测试命令
.PHONY: build test clean run debug

build:
	go build -o bin/fake-kernel ./cmd/fake-kernel

test:
	go test ./internal/... -v

clean:
	rm -rf bin/ logs/

run: build
	./bin/fake-kernel

debug: build
	gdb ./bin/fake-kernel