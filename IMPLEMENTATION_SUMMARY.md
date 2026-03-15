# MVP2 Golang 后端实现总结

## ✅ 完成的工作

### 1. 项目结构

已创建完整的 Golang 项目结构：

```
chimera-monitor-backend/
├── cmd/
│   └── main.go                  # 独立模式启动程序
├── core/
│   └── monitor.go               # 核心业务逻辑（Trace/Span/网络处理）
├── storage/
│   ├── database.go              # SQLite 数据库管理（按天分库 + 双层缓冲）
│   └── log_writer.go            # JSON Lines 日志写入器
├── http/
│   └── server.go                # HTTP + WebSocket 服务器（Gin）
├── ffi/
│   └── ffi.go                   # FFI 接口（C 共享库导出）
├── scripts/
│   └── build.py                 # Python 跨平台构建脚本
├── go.mod                       # Go 模块定义
└── README.md                    # 完整使用说明
```

### 2. 核心功能

#### 2.1 双模式支持
- **独立模式**: `go run cmd/main.go -standalone`
- **FFI 模式**: 编译为动态库嵌入 Flutter

#### 2.2 存储设计

**数据库架构：**
- `main.db`: 永久库，存储聚合数据（business_hourly, daily_summary, alerts）
- `monitor_YYYYMMDD.db`: 按天分库，存储原始数据（traces, spans, network_records）
- 自动切换：每天 23:59 切换到新数据库
- 自动清理：删除 7 天前的旧数据库

**双写策略：**
```go
// 1. 写入 JSON Lines（带 500ms 缓冲）
storage.LogWriter.Write("trace_start", logData)

// 2. 写入 SQLite
todayDB.Exec(`INSERT INTO traces (...) VALUES (?, ?, ?, 'running', ?)`, ...)
```

#### 2.3 HTTP/WebSocket API

**HTTP 端点：**
- `POST /api/trace/start` - 开始 Trace
- `POST /api/trace/end` - 结束 Trace
- `POST /api/span/start` - 开始 Span
- `POST /api/span/end` - 结束 Span
- `POST /api/network/track` - 记录网络请求
- `GET /health` - 健康检查

**WebSocket 端点：**
- `ws://localhost:32230/ws`
- 支持所有 HTTP API 的 WebSocket 版本
- 实时推送系统指标（TODO）

#### 2.4 FFI 接口

导出的 C 函数：
```c
GoInt Init(GoString configJson);
GoString StartTrace(GoString traceType, GoString metadataJson);
GoString StartSpan(GoString traceId, GoString spanName, GoString parentSpanId);
void EndSpan(GoString traceId, GoString spanId);
void EndTrace(GoString traceId);
void TrackNetwork(GoString recordJson);
void Shutdown();
```

### 3. 构建脚本

Python 跨平台构建脚本 (`scripts/build.py`)：

```bash
# 构建所有目标
python scripts/build.py all

# 仅构建独立服务器
python scripts/build.py standalone

# 仅构建 macOS FFI 库
python scripts/build.py ffi-macos

# 构建 Windows FFI DLL
python scripts/build.py ffi-windows

# 构建 Linux FFI 共享库
python scripts/build.py ffi-linux
```

### 4. 文件清单

| 文件 | 说明 | 状态 |
|------|------|------|
| `go.mod` | Go 模块依赖 | ✅ 完成 |
| `cmd/main.go` | 独立模式入口 | ✅ 完成 |
| `core/monitor.go` | 核心业务逻辑 | ✅ 完成 |
| `storage/database.go` | 数据库管理 | ✅ 完成 |
| `storage/log_writer.go` | 日志写入器 | ✅ 完成 |
| `http/server.go` | HTTP/WebSocket 服务器 | ✅ 完成 |
| `ffi/ffi.go` | FFI 接口层 | ✅ 完成 |
| `scripts/build.py` | Python 构建脚本 | ✅ 完成 |
| `README.md` | 完整使用说明 | ✅ 完成 |

### 5. 待完善的功能

#### 5.1 系统指标采集（需要 native 调用）
- [ ] CPU 使用率采集（Windows: GetSystemTimes）
- [ ] 内存使用率采集（Windows: GlobalMemoryStatusEx）
- [ ] 磁盘空间采集（Windows: GetDiskFreeSpaceEx）
- [ ] 网络 Ping 测试（Windows: IcmpSendEcho）
- [ ] DNS 延迟测试
- [ ] 外网连接测试

#### 5.2 MCP 服务器
- [ ] 启动/停止/重启服务器 API
- [ ] 实时日志查看
- [ ] 日志文件搜索
- [ ] Hot reload 支持

#### 5.3 WebSocket 实时推送
- [ ] WebSocket 管理器实现
- [ ] 每秒广播 CPU/内存指标
- [ ] 告警实时推送

#### 5.4 聚合任务
- [ ] 小时聚合（business_hourly）
- [ ] 日终聚合（daily_summary）
- [ ] 磁盘历史聚合（disk_daily）

#### 5.5 告警检测
- [ ] CPU 过高告警
- [ ] 内存不足告警
- [ ] 磁盘空间不足告警
- [ ] 网络异常告警

## 使用方法

### 1. 开发调试（独立模式）

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend

# 下载依赖
go mod download

# 运行独立服务器
go run cmd/main.go \
  -http-port 32230 \
  -mcp-port 32231 \
  -data-dir ./data \
  -standalone
```

### 2. 生产部署（FFI 模式）

```bash
# 编译 FFI 库
python scripts/build.py ffi-macos

# 输出：
# build/libchimera_monitor.dylib (macOS)
# build/chimera_monitor.dll (Windows)
# build/libchimera_monitor.so (Linux)
```

### 3. Flutter 集成

在 Flutter 项目中：

```dart
// Debug 模式：使用 WebSocket
final adapter = WebSocketMonitorAdapter();
await PosMonitor.instance.init(
  adapter: adapter,
  config: PosMonitorConfig(
    storeId: '1',
    posCode: 'POS001',
    port: 32230,
    standaloneMode: kDebugMode,  // true
    dataDir: appDataDir,
  ),
);

// Release 模式：使用 FFI
final adapter = FFIMonitorAdapter();
await PosMonitor.instance.init(...);
```

## 技术栈

- **Web 框架**: Gin
- **WebSocket**: gorilla/websocket
- **数据库**: modernc.org/sqlite (纯 Go 实现)
- **JSON**: encoding/json
- **FFI**: C shared library (buildmode=c-shared)

## 下一步计划

1. **MVP3**: 系统监控（CPU/内存/磁盘）+ 网络监控 + 进程监控
   - 实现 native 采集层（C++）
   - Go 调用 C++（CGO）
   - 实时指标表维护
   - WebSocket 实时推送

2. **MVP4**: 数据同步（边缘→中心）
   - 实现 sync 客户端
   - 小时级增量同步
   - 日终完整同步
   - 告警实时推送

3. **MVP5**: 中心服务器
   - ClickHouse 集成
   - MySQL 集成
   - MinIO 集成
   - 多店聚合分析

4. **MVP6**: Web 大盘（边缘端）
   - 内嵌 Web 服务器
   - Dashboard 页面
   - WebSocket 实时更新
   - 图表展示

## 验收标准

- [x] 项目结构完整
- [x] 双模式架构实现
- [x] 数据库按天分库
- [x] 双写策略（JSON + SQLite）
- [x] HTTP 服务器运行
- [x] WebSocket 连接可用
- [x] FFI 接口导出
- [x] 构建脚本可用
- [ ] 系统指标采集（MVP3）
- [ ] MCP 服务器（部分完成）
- [ ] 实时推送（MVP3）
- [ ] 聚合任务（MVP3）

## 注意事项

1. **CGO 依赖**: FFI 模式需要 CGO，确保安装了 Xcode Command Line Tools
2. **跨平台编译**: Windows 目标需要 mingw-w64 编译器
3. **SQLite 并发**: 已启用 WAL 模式提高并发性能
4. **日志缓冲**: 500ms 刷新，平衡性能和可靠性
5. **数据目录**: 必须指定 `-data-dir` 参数
