// 日志工具
package utils

import (
	"fmt"
	"log"
	"os"
	"sync"
)

// LogLevel 日志级别
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

// Logger 日志器
type Logger struct {
	level   LogLevel
	loggers map[LogLevel]*log.Logger
	file    *os.File
	mu      sync.RWMutex
}

// NewLogger 创建日志器
func NewLogger(level LogLevel, logFile string) (*Logger, error) {
	logger := &Logger{
		level:   level,
		loggers: make(map[LogLevel]*log.Logger),
	}

	// 默认输出到标准输出
	output := os.Stdout

	// 如果指定了日志文件，则输出到文件
	if logFile != "" {
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %v", err)
		}
		logger.file = file
		output = file
	}

	// 创建不同级别的日志记录器
	logger.loggers[LevelDebug] = log.New(output, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
	logger.loggers[LevelInfo] = log.New(output, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	logger.loggers[LevelWarn] = log.New(output, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile)
	logger.loggers[LevelError] = log.New(output, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	logger.loggers[LevelFatal] = log.New(output, "FATAL: ", log.Ldate|log.Ltime|log.Lshortfile)

	return logger, nil
}

// Debug 调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.level <= LevelDebug {
		l.loggers[LevelDebug].Output(2, fmt.Sprintf(format, args...))
	}
}

// Info 信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.level <= LevelInfo {
		l.loggers[LevelInfo].Output(2, fmt.Sprintf(format, args...))
	}
}

// Warn 警告日志
func (l *Logger) Warn(format string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.level <= LevelWarn {
		l.loggers[LevelWarn].Output(2, fmt.Sprintf(format, args...))
	}
}

// Error 错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.level <= LevelError {
		l.loggers[LevelError].Output(2, fmt.Sprintf(format, args...))
	}
}

// Fatal 致命错误日志
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.level <= LevelFatal {
		l.loggers[LevelFatal].Output(2, fmt.Sprintf(format, args...))
		os.Exit(1)
	}
}

// Close 关闭日志器
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		return l.file.Close()
	}
	return nil
}
