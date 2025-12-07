# 假内核系统

这是一个教学用的操作系统内核模拟器，用于演示操作系统核心概念如进程管理、内存管理、调度器等。

## 目录结构

```
fake-kernel/
├── go.mod                          # Go模块定义
├── go.sum                          # 依赖校验
├── main.go                         # 程序主入口
├── README.md                       # 项目说明
├── Makefile                        # 构建脚本
├── config/                         # 配置文件目录
│   ├── config.yaml                 # 主配置文件
│   └── development.yaml            # 开发环境配置
├── cmd/                            # 命令行入口
│   ├── fake-kernel/                # 假内核主程序
│   │   └── main.go
│   └── test-app/                   # 测试应用程序
│       └── main.go
├── internal/                       # 内部模块（不对外暴露）
│   ├── kal/                        # 模块管理器
│   ├── interceptor/                 # 中断截取模块
│   ├── queue/                      # 队列通信模块
│   ├── memory/                     # 内存管理模块
│   ├── process/                    # 进程管理模块
│   ├── vcpu/                       # VCPU模块（仅修改此目录）
│   ├── scheduler/                  # 调度器模块
│   ├── syscall/                    # 系统调用处理
│   ├── kernel/                     # 假内核核心
│   └── utils/                      # 工具函数
├── pkg/                            # 可对外暴露的包
│   └── sysapi/                     # 系统API接口
└── scripts/                        # 构建和测试脚本
    ├── build.sh
    ├── test.sh
    └── run.sh
```

## 快速开始

```bash
# 构建项目
make build

# 运行项目
make run

# 运行测试
make test
```