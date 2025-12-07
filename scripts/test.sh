#!/bin/bash
# 测试脚本

echo "Running tests..."
go test ./internal/... -v

if [ $? -eq 0 ]; then
    echo "Tests passed!"
else
    echo "Tests failed!"
    exit 1
fi