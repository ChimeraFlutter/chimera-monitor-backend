# Chimera Monitor Backend - 快速启动

## ✅ 环境已就绪

- Go 项目路径：`/Users/mac/trans/repos/chimera-monitor-backend`
- 依赖已下载：`go mod tidy` 完成
- 数据目录：`./bin/data/`

## 🚀 启动方式

### 方式 1: Python 脚本（推荐）

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend
python3 scripts/run.py
```

### 方式 2: 直接启动

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend
go run cmd/main.go -http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone
```

### 方式 3: 通过 MCP（AI 控制）

对 AI 说：
```
请启动 Golang Monitor：
1. 调用 golang-runner 的 start_monitor_golang 工具
2. project_dir: /Users/mac/trans/repos/chimera-monitor-backend
3. args: -http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone
4. 等待 5 秒后查看 console_snapshot 确认启动成功
```

## 📊 验证启动成功

看到以下日志表示成功：
```
🚀 Chimera Monitor Backend Starting...
   HTTP Port: 32230
   MCP Port: 32231
   Data Dir: /Users/mac/trans/repos/chimera-monitor-backend/bin/data
   Mode: Standalone
✅ Storage initialized
✅ Core initialized
✅ HTTP server started
✅ WebSocket server started
✅ Scheduler started
🎉 Chimera Monitor Backend is ready!
```

## 🧪 测试 API

### 健康检查
```bash
curl http://localhost:32230/health
```

### 开始 Trace
```bash
curl -X POST http://localhost:32230/api/trace/start \
  -H "Content-Type: application/json" \
  -d '{"traceType":"open_table","metadata":{"tableNo":"A01"}}'
```

### WebSocket 连接
```
ws://localhost:32230/ws
```

## 📁 数据文件

启动后会创建：
- `bin/data/dbs/monitor_YYYYMMDD.db` - 当天数据库
- `bin/data/dbs/main.db` - 主数据库（聚合数据）
- `bin/data/logs/trace_start_*.jsonl` - Trace 日志
- `bin/data/logs/network_*.jsonl` - 网络请求日志

## ⏹️ 停止服务器

按 `Ctrl+C` 停止运行中的服务器

## 🔧 问题排查

### 端口被占用
```bash
lsof -i :32230
kill -9 <PID>
```

### 数据库错误
```bash
rm -rf bin/data/dbs/*.db
重新启动即可
```

## 🎯 下一步

1. 启动 Golang Monitor
2. 启动 Flutter App（Debug 模式，WebSocket 连接）
3. 在 Flutter 中执行开台操作
4. 观察 Golang 控制台的 Trace 记录
