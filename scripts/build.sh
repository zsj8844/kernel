#!/bin/bash
# 构建脚本

echo "Building fake-kernel..."
go build -o bin/fake-kernel ./cmd/fake-kernel

if [ $? -eq 0 ]; then
    echo "Build successful!"
else
    echo "Build failed!"
    exit 1
fi