# Chimera Monitor Backend

 chimera-monitor-backend 是一个用于 POS 监控系统的双模式 Golang 后端：
- **独立模式**: 作为独立服务器运行，通过 WebSocket 与 Flutter 通信（开发调试用）
- **FFI 模式**: 编译为动态库嵌入 Flutter（生产环境用）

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
│   └── server.go            # Gin + WebSocket 实现
├── ffi/                      # FFI 接口层
│   └── ffi.go               # C 共享库导出函数
├── scripts/                  # 构建脚本
│   └── build.py             # Python 跨平台构建脚本
├── build/                    # 构建输出目录（自动生成）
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

#### 构建 Windows FFI DLL

```bash
python scripts/build.py ffi-windows
```

#### 构建 Linux FFI 共享库

```bash
python scripts/build.py ffi-linux
```

### 3. 运行独立服务器

```bash
./build/chimera-monitor \
  -http-port 32230 \
  -mcp-port 32231 \
  -data-dir /path/to/data \
  -standalone
```

**参数说明：**
- `-http-port`: HTTP 和 WebSocket 服务端口（默认：32230）
- `-mcp-port`: MCP 服务器端口（默认：32231）
- `-data-dir`: 数据存储目录（必需）
- `-standalone`: 以独立模式运行（不加则为 FFI 模式）

### 4. 测试连接

```bash
# 健康检查
curl http://localhost:32230/health

# WebSocket 连接（需要 wscat 或类似工具）
wscat -c ws://localhost:32230/ws
```

## API 接口

### HTTP API

#### 1. 开始 Trace
```bash
POST /api/trace/start
Content-Type: application/json

{
  "traceType": "open_table",
  "metadata": {"tableNo": "A01"}
}

Response:
{
  "traceId": "trace_1710316800000"
}
```

#### 2. 开始 Span
```bash
POST /api/span/start
Content-Type: application/json

{
  "traceId": "trace_1710316800000",
  "spanName": "POST /api/openTable",
  "parentSpanId": ""
}

Response:
{
  "spanId": "span_1710316800000"
}
```

#### 3. 结束 Span
```bash
POST /api/span/end
Content-Type: application/json

{
  "traceId": "trace_1710316800000",
  "spanId": "span_1710316800000"
}
```

#### 4. 结束 Trace
```bash
POST /api/trace/end
Content-Type: application/json

{
  "traceId": "trace_1710316800000"
}
```

#### 5. 记录网络请求
```bash
POST /api/network/track
Content-Type: application/json

{
  "callId": "123456",
  "url": "ws://localhost:32230/h5",
  "method": "WebSocket",
  "startTime": 1710316800000,
  "endTime": 1710316800150,
  "statusCode": 200,
  "errorMessage": null
}
```

### WebSocket API

连接到 `ws://localhost:32230/ws`，发送 JSON 消息：

```json
{
  "requestId": "unique_id_123",
  "method": "startTrace",
  "params": {
    "traceType": "open_table",
    "metadata": {"tableNo": "A01"}
  }
}
```

**支持的方法：**
- `init`: 初始化配置
- `startTrace`: 开始 Trace
- `startSpan`: 开始 Span
- `endSpan`: 结束 Span
- `endTrace`: 结束 Trace
- `trackNetwork`: 记录网络请求
- `shutdown`: 关闭连接

## FFI 接口

### C 头文件示例

编译 FFI 库后会生成 `.h` 头文件：

```c
// libchimera_monitor.h
typedef int GoInt;
typedef char* GoString;

GoInt Init(GoString configJson);
GoString StartTrace(GoString traceType, GoString metadataJson);
GoString StartSpan(GoString traceId, GoString spanName, GoString parentSpanId);
void EndSpan(GoString traceId, GoString spanId);
void EndTrace(GoString traceId);
void TrackNetwork(GoString recordJson);
void Shutdown();
```

### Dart FFI 调用示例

```dart
import 'dart:ffi';

final lib = DynamicLibrary.open('libchimera_monitor.dylib');

final init = lib.lookupFunction<Int32 Function(Pointer<Utf8>), int Function(String)>('Init');
final startTrace = lib.lookupFunction<Pointer<Utf8> Function(Pointer<Utf8>, Pointer<Utf8>), 
    Pointer<Utf8> Function(String, String)>('StartTrace');

// 初始化
final config = '{"storeId":"1","posCode":"POS001",...}';
init(config.toNativeUtf8());

// 开始 Trace
final traceId = startTrace('open_table'.toNativeUtf8(), '{}'.toNativeUtf8());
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

### 数据库表结构

#### 当天库 (monitor_YYYYMMDD.db)

- `traces`: Trace 记录
- `spans`: Span 记录
- `network_records`: 网络请求记录
- `metrics_live`: 实时 CPU/内存指标（5 分钟保留）
- `network_live`: 实时网络延迟（5 分钟保留）
- `process_live`: 进程监控（5 分钟保留）
- `disk_snapshot`: 磁盘快照

#### 主库 (main.db)

- `business_hourly`: 业务小时聚合
- `daily_summary`: 每日统计汇总
- `disk_daily`: 磁盘历史趋势
- `alerts`: 告警记录

### 日志格式（JSON Lines）

```jsonl
{"type":"trace_start","timestamp":1710316800000,"traceId":"trace_xxx","traceType":"open_table","metadata":{"tableNo":"A01"}}
{"type":"span_start","timestamp":1710316800010,"traceId":"trace_xxx","spanId":"span_xxx","spanName":"POST /api/openTable"}
{"type":"network","timestamp":1710316800150,"callId":"123456","url":"ws://localhost:32230/h5","duration":150,"statusCode":200}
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
go run cmd/main.go -data-dir ./data -standalone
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

## MCP 服务器（Model Context Protocol）

MCP 服务器提供 AI 辅助调试功能：

- 启动/停止/重启服务器
- 查看实时日志
- 搜索日志文件
- Hot reload（开发模式）

**端口：** 32231

## 开发工具

### Air 热重载（开发模式）

安装 Air：
```bash
go install github.com/cosmtrek/air@latest
```

创建 `.air.tomv` 配置文件，然后运行：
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
