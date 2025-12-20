// 主程序入口
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fake-kernel/internal/kernel"
	"fake-kernel/internal/utils"
)

var (
	configFile = flag.String("config", "config/config.yaml", "Configuration file path")
	logLevel   = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	version    = flag.Bool("version", false, "Show version information")
)

func main() {
	// 解析命令行参数
	flag.Parse()

	// 显示版本信息
	if *version {
		fmt.Println("Fake Kernel v1.0")
		return
	}

	// 创建日志器
	logLevelEnum := utils.LevelInfo
	switch *logLevel {
	case "debug":
		logLevelEnum = utils.LevelDebug
	case "warn":
		logLevelEnum = utils.LevelWarn
	case "error":
		logLevelEnum = utils.LevelError
	}

	logger, err := utils.NewLogger(logLevelEnum, "")
	if err != nil {
		fmt.Printf("Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info("Fake Kernel Main Program Starting...")

	// 加载配置文件
	logger.Info("Loading configuration from %s", *configFile)
	// 在实际实现中，这里会加载配置文件
	// config, err := LoadConfig(*configFile)
	// if err != nil {
	//     logger.Error("Failed to load configuration: %v", err)
	//     os.Exit(1)
	// }

	// 创建假内核实例
	fakeKernel := &kernel.FakeKernelImpl{}

	// 初始化假内核
	logger.Info("Initializing fake kernel...")
	if err := fakeKernel.Initialize(); err != nil {
		logger.Error("Failed to initialize fake kernel: %v", err)
		os.Exit(1)
	}

	// 启动假内核
	logger.Info("Starting fake kernel...")
	if err := fakeKernel.Run(); err != nil {
		logger.Error("Failed to run fake kernel: %v", err)
		os.Exit(1)
	}

	logger.Info("Fake Kernel is now running. Press Ctrl+C to stop.")

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 等待停止信号或超时
	select {
	case <-sigChan:
		logger.Info("Received interrupt signal, shutting down...")
	case <-time.After(60 * time.Second):
		logger.Info("Timeout reached, shutting down...")
	}

	// 关闭假内核
	logger.Info("Shutting down fake kernel...")
	if err := fakeKernel.Shutdown(); err != nil {
		logger.Error("Error shutting down fake kernel: %v", err)
	}

	logger.Info("Fake Kernel Stopped.")
}
