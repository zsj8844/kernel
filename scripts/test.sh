#!/bin/bash

# 进入项目根目录
cd "$(dirname "$0")"/.. || exit 1

# 清理模块缓存并更新依赖
echo "Cleaning module cache..."
go clean -modcache

echo "Tidying modules..."
go mod tidy

echo "Running fake kernel..."
sudo go run cmd/fake-kernel/main.go