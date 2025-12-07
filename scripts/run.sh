#!/bin/bash
# 运行脚本

echo "Running fake-kernel..."
./bin/fake-kernel

if [ $? -eq 0 ]; then
    echo "fake-kernel exited normally."
else
    echo "fake-kernel exited with error."
    exit 1
fi