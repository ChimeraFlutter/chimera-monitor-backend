# Chimera Monitor Backend

chimera-monitor-backend 是一个用于 POS 监控系统的双模式 Golang 后端：
- **独立模式**: 作为独立服务器运行，通过 WebSocket 与 Flutter 通信（开发调试用）
- **FFI 模式**: 编译为动态库嵌入 Flutter（生产环境用）

## 最新特性 (MVP7)

✅ **Web 前端已嵌入** - 监控界面直接内置于 Golang 二进制中
✅ **零部署** - 无需额外部署前端，浏览器直接访问即可
✅ **跨平台** - 支持 macOS/Windows/Linux，前端自动适配

## 使用方式

### 1. Flutter 启动监控服务

在 Flutter 代码中调用 FFI 启动监控服务：

```dart
import 'package:pos_monitor/pos_monitor.dart';

// 初始化监控
await Monitor.initialize(Config(
  mode: MonitorMode.websocket,
  serverHost: 'localhost',
  serverPort: 32230,
  mcpPort: 32231,
  apiKey: 'your-api-key',
));

// 启动服务
await Monitor.start();
```

### 2. 浏览器访问监控页面

服务启动后，在浏览器中打开：
```
http://localhost:32230/monitor
```

即可看到完整的监控界面，包括：
- 实时 CPU/内存/网络图表
- 进程状态监控
- 慢请求分析
- 诊断报告生成

## 项目结构

```
chimera-monitor-backend/
├── cmd/                      # 应用程序入口
│   └── main.go              # 独立模式启动程序
├── core/                     # 核心业务逻辑
│   └── monitor.go           # Trace/Span/网络追踪处理
├── storage/                  # 存储层
│   ├── database.go          # SQLite 数据库管理（按天分库）
│   └── log_writer.go        # JSON Lines 日志写入（带缓冲）
├── http/                     # HTTP/WebSocket 服务器
│   ├── server.go            # Gin + WebSocket 实现
│   └── frontend.go          # 嵌入式前端服务
├── mcp/                      # MCP 服务器
│   ├── server.go            # JSON-RPC 2.0 服务
│   └── methods.go           # MCP 方法实现
├── ffi/                      # FFI 接口层
│   └── ffi.go               # C 共享库导出函数
├── native/windows/           # 原生系统调用
│   ├── process_windows.go   # 进程监控
│   ├── sysmon_windows.go    # 系统指标
│   ├── disk_windows.go      # 磁盘信息
│   └── network_*.go         # 网络延迟
├── scripts/                  # 构建脚本
│   ├── build.py             # Python 跨平台构建脚本
│   └── test_mvp7.py         # MVP7 验收测试
├── http/dist/                # 嵌入式前端资源（构建产物）
├── go.mod                    # Go 模块定义
└── README.md                 # 本文档
```

## 快速开始

### 1. 安装依赖

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend
go mod download
```

### 2. 构建项目

#### 构建所有目标（推荐）

```bash
python scripts/build.py all
```

#### 仅构建独立服务器

```bash
python scripts/build.py standalone
```

#### 仅构建 macOS FFI 库

```bash
python scripts/build.py ffi-macos
```

### 3. 运行独立服务器

```bash
./build/chimera-monitor \
  -http-port 32230 \
  -mcp-port 32231 \
  -data-dir /path/to/data \
  -api-key your-secret-key \
  -standalone
```

**参数说明：**
- `-http-port`: HTTP 和 WebSocket 服务端口（默认：32230）
- `-mcp-port`: MCP 服务器端口（默认：32231）
- `-data-dir`: 数据存储目录（必需）
- `-api-key`: MCP API 密钥（必需）
- `-standalone`: 以独立模式运行（不加则为 FFI 模式）

### 4. 访问监控页面

打开浏览器访问：
```
http://localhost:32230/monitor
```

默认登录账号：
- 用户名：`admin`
- 密码：`chimera2025`

## API 接口

### HTTP API

完整的 HTTP API 文档请参考 [API_DOCS.md](docs/API_DOCS.md)

### MCP Server (Model Context Protocol)

MCP 服务器提供 AI 辅助调试功能，支持 JSON-RPC 2.0 协议：

**认证方式**
- Header: `X-API-Key: your-api-key`
- 或: `Authorization: Bearer your-api-key`

**MCP 方法**

| 方法 | 描述 | 参数 |
|------|------|------|
| `get_metrics` | 获取系统实时指标 | - |
| `get_process_list` | 获取监控进程列表 | - |
| `get_slow_requests` | 获取慢请求 TOP 排行 | `threshold`, `limit` |
| `get_alerts` | 获取告警列表 | `status` (active/resolved/all) |
| `generate_report` | 生成 Markdown 诊断报告 | `date` (YYYY-MM-DD) |
| `query_traces` | 查询链路追踪 | `callId`, `traceType`, `limit` |

**调用示例**

```bash
# 获取方法列表
curl http://localhost:32231/methods -H "X-API-Key: your-key"

# 调用 get_metrics
curl -X POST http://localhost:32231/invoke \
  -H "X-API-Key: your-key" \
  -H "Content-Type: application/json" \
  -d '{"method":"get_metrics","id":1}'

# 生成报告
curl -X POST http://localhost:32231/invoke \
  -H "X-API-Key: your-key" \
  -H "Content-Type: application/json" \
  -d '{"method":"generate_report","params":{"date":"2026-03-15"},"id":1}'
```

## 数据存储

### 目录结构

```
{data-dir}/
├── logs/
│   ├── trace_start_YYYYMMDD.jsonl
│   ├── trace_end_YYYYMMDD.jsonl
│   ├── span_start_YYYYMMDD.jsonl
│   ├── span_end_YYYYMMDD.jsonl
│   └── network_YYYYMMDD.jsonl
└── dbs/
    ├── main.db                    # 永久库（聚合数据）
    ├── monitor_YYYYMMDD.db        # 当天库（原始数据）
    └── monitor_YYYYMMDD.db-shm    # SQLite 共享内存
    └── monitor_YYYYMMDD.db-wal    # SQLite 预写日志
```

## 双模式架构

### 独立模式（开发调试）

```
Flutter App <--WebSocket--> Golang Server (独立进程)
                   端口：32230
```

**优点：**
- 可以快速迭代 Golang 代码，无需重新编译 Flutter
- 可以使用 Air 实现热重载
- 方便调试和日志查看

**启动命令：**
```bash
go run cmd/main.go -data-dir ./data -standalone -api-key your-key
```

### FFI 模式（生产环境）

```
Flutter App <--FFI--> libchimera_monitor.dylib
```

**优点：**
- 单进程，性能更好
- 减少部署复杂度
- 更适合边缘设备

**编译命令：**
```bash
python scripts/build.py ffi-macos
```

## 验收测试

MVP7 包含完整的验收测试套件：

```bash
# 运行 MVP7 验收测试（19 个测试用例）
python3 scripts/test_mvp7.py

# 指定端口和 API Key
python3 scripts/test_mvp7.py --http-port 32230 --mcp-port 32231 --api-key your-key
```

测试覆盖：
- ✅ HTTP API 端点（10 项）
- ✅ MCP Server 方法（9 项）

## 开发工具

### Air 热重载（开发模式）

安装 Air：
```bash
go install github.com/cosmtrek/air@latest
```

创建 `.air.toml` 配置文件，然后运行：
```bash
air
```

### 日志查看

```bash
# 实时查看日志
tail -f logs/network_*.jsonl | jq .

# 搜索特定 Trace
grep "trace_xxx" logs/*.jsonl | jq .
```

## 注意事项

1. **数据目录**: 必须通过 `-data-dir` 参数指定，或使用默认路径
2. **CGO 依赖**: FFI 模式需要 CGO，确保安装了 Xcode Command Line Tools（macOS）
3. **跨平台编译**: Windows 目标需要 mingw-w64 编译器
4. **SQLite 并发**: 使用 WAL 模式提高并发性能
5. **日志缓冲**: 默认 500ms 刷新一次缓冲区，平衡性能和可靠性

## 许可证

MIT License
