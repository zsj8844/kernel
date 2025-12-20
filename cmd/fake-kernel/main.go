package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"fake-kernel/internal/kernel"
)

func main() {
	// 1. 解析命令行参数
	// 2. 加载配置文件
	// 3. 启动假内核
	// 4. 设置信号处理
	// 5. 等待停止信号

	fmt.Println("Fake Kernel Main Program Starting...")

	// 创建假内核实例
	fakeKernel := &kernel.FakeKernelImpl{}

	// 初始化假内核
	if err := fakeKernel.Initialize(); err != nil {
		fmt.Printf("Failed to initialize fake kernel: %v\n", err)
		// 添加更详细的错误信息
		fmt.Printf("详细错误信息: %+v\n", err)
		os.Exit(1)
	}

	// 启动假内核
	if err := fakeKernel.Run(); err != nil {
		fmt.Printf("Failed to run fake kernel: %v\n", err)
		// 添加更详细的错误信息
		fmt.Printf("详细错误信息: %+v\n", err)
		os.Exit(1)
	}

	fmt.Println("Fake Kernel is now running. Press Ctrl+C to stop.")

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 等待停止信号
	<-sigChan
	fmt.Println("\nReceived interrupt signal, shutting down...")

	// 关闭假内核
	if err := fakeKernel.Shutdown(); err != nil {
		fmt.Printf("Error shutting down fake kernel: %v\n", err)
		// 添加更详细的错误信息
		fmt.Printf("详细错误信息: %+v\n", err)
	}

	fmt.Println("Fake Kernel Stopped.")
}
