# Python 脚本使用指南

所有 Shell 脚本已替换为 Python 实现，跨平台兼容（macOS/Linux/Windows）。

---

## 📁 脚本清单

```
chimera-monitor-backend/scripts/
├── start.py              # 主启动脚本（替代 run.sh）
├── mcp_client.py         # MCP 客户端示例（AI 调用演示）
├── requirements.txt      # Python 依赖
└── test_mvp3.py          # MVP3 测试脚本
```

---

## 🚀 快速开始

### 1. 安装 Python 依赖

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend
pip3 install -r scripts/requirements.txt
```

### 2. 启动监控服务

#### 基本启动

```bash
python3 scripts/start.py
```

默认配置：
- HTTP 端口：32230
- MCP 端口：32231
- 数据目录：./bin/data
- 模式：独立模式

#### 自定义配置

```bash
python3 scripts/start.py \
  --http-port 32230 \
  --mcp-port 32231 \
  --data-dir ./bin/data \
  --api-key "your-secret-key"
```

#### 开发模式（自动重启）

```bash
python3 scripts/start.py --watch
```

监听 `.go` 文件变化，自动编译并重启。

#### 先编译再运行

```bash
python3 scripts/start.py --build
```

---

## 🔧 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--http-port` | HTTP 服务器端口 | 32230 |
| `--mcp-port` | MCP 服务器端口 | 32231 |
| `--data-dir` | 数据目录 | ./bin/data |
| `--api-key` | MCP API Key | 自动生成 |
| `--standalone` | 独立模式 | True |
| `--build` | 先编译 | False |
| `--watch` | 监听模式 | False |

---

## 🤖 MCP 客户端使用

### 基本用法

```bash
# 查看系统指标
python3 scripts/mcp_client.py --action metrics

# 查看慢请求
python3 scripts/mcp_client.py --action slow --threshold 3000 --limit 20

# 查看活跃告警
python3 scripts/mcp_client.py --action alerts

# 生成诊断报告
python3 scripts/mcp_client.py --action report

# 列出所有可用方法
python3 scripts/mcp_client.py --action list
```

### Python 代码集成

```python
from scripts.mcp_client import MCPClient

# 初始化客户端
client = MCPClient(
    base_url="http://localhost:32231",
    api_key="your-api-key"
)

# 获取系统指标
metrics = client.get_metrics()
print(f"CPU: {metrics['cpu']}%")
print(f"Memory: {metrics['memory']}%")

# 分析慢请求
slow_reqs = client.get_slow_requests(threshold=2000, limit=10)
for req in slow_reqs['requests']:
    print(f"{req['callId']}: {req['duration']/1000:.2f}s")

# 生成 Markdown 报告
report = client.generate_report()
print(report)

# 保存到文件
with open('report.md', 'w') as f:
    f.write(report)
```

---

## 📋 MCP 可用方法

| 方法名 | 说明 | 参数 |
|--------|------|------|
| `get_metrics` | 获取实时系统指标 | - |
| `get_process_list` | 获取进程列表 | - |
| `get_slow_requests` | 获取慢请求分析 | threshold, limit |
| `get_alerts` | 获取告警列表 | status |
| `generate_report` | 生成 Markdown 报告 | date, options |
| `query_traces` | 查询链路追踪 | callId |

---

## 🔐 API Key 认证

### 方式 1：命令行指定

```bash
python3 scripts/start.py --api-key "my-secret-key"
```

### 方式 2：环境变量

```bash
export MCP_API_KEY="my-secret-key"
python3 scripts/start.py
```

### 方式 3：MCP 客户端

```bash
python3 scripts/mcp_client.py --api-key "my-secret-key"
```

或在代码中：

```python
client = MCPClient(api_key="my-secret-key")
```

---

## 🧪 测试示例

### 测试所有功能

```bash
# 1. 启动服务
python3 scripts/start.py --build &

# 2. 等待 5 秒
sleep 5

# 3. 测试 MCP 连接
python3 scripts/mcp_client.py --action list

# 4. 测试系统指标
python3 scripts/mcp_client.py --action metrics

# 5. 停止服务
pkill -f "bin/monitor"
```

---

## 🛠️ 开发模式

### 自动热重载

```bash
# 安装依赖
pip3 install watchdog

# 启动开发模式
python3 scripts/start.py --watch
```

修改 `.go` 文件后会自动：
1. 检测到文件变化
2. 停止旧进程
3. 重新编译
4. 启动新进程

### 配合 Air 使用

```bash
# 安装 Air
go install github.com/cosmtrek/air@latest

# 创建 .air.toml
cat > .air.toml << 'TOML'
[build]
cmd = "go build -o bin/monitor ./cmd/main.go"
bin = "./bin/monitor --http-port 32230 --mcp-port 32231 --standalone"
include = ["*.go"]
exclude = ["bin/*", "scripts/*"]
TOML

# 启动
air
```

---

## 📊 Web Dashboard 访问

启动后访问：

- **Web 前端**: http://localhost:32230/dashboard
- **HTTP API**: http://localhost:32230/api/health
- **WebSocket**: ws://localhost:32230/ws
- **MCP Server**: http://localhost:32231

---

## ❌ 常见问题

### 1. 权限错误

```bash
# macOS/Linux: 添加执行权限
chmod +x scripts/*.py

# Windows: 使用 python 命令
python scripts/start.py
```

### 2. 端口被占用

```bash
# 查找占用端口的进程
lsof -i :32230

# 杀死进程
kill -9 <PID>

# 或使用不同端口
python3 scripts/start.py --http-port 8080
```

### 3. Go 编译失败

```bash
# 检查 Go 版本
go version

# 需要 Go 1.21+
# 下载地址：https://go.dev/dl/
```

### 4. MCP 连接失败

```bash
# 检查服务是否运行
curl http://localhost:32231/methods

# 检查 API Key 是否正确
curl -H "X-API-Key: your-key" http://localhost:32231/methods
```

---

## 📝 迁移指南

### 从 Shell 脚本迁移

**旧方式 (shell):**
```bash
./scripts/run.sh --port 32230
```

**新方式 (Python):**
```bash
python3 scripts/start.py --http-port 32230
```

### 优势

✅ 跨平台兼容（Windows/macOS/Linux）  
✅ 更丰富的错误提示  
✅ 支持热重载（--watch）  
✅ 更好的参数验证  
✅ 易于扩展和维护  

---

## 🎯 最佳实践

1. **生产环境**: 使用固定的 API Key
   ```bash
   python3 scripts/start.py --api-key "$(openssl rand -hex 32)"
   ```

2. **开发环境**: 使用监听模式
   ```bash
   python3 scripts/start.py --watch
   ```

3. **调试模式**: 查看详细日志
   ```bash
   # 设置环境变量
   export DEBUG=true
   python3 scripts/start.py
   ```

4. **批量测试**: 使用 MCP 客户端脚本
   ```bash
   for action in metrics slow alerts; do
     python3 scripts/mcp_client.py --action $action
   done
   ```

---

## 📞 技术支持

遇到问题请检查：

1. Python 版本 >= 3.8
2. Go 版本 >= 1.21
3. 依赖已安装：`pip3 install -r scripts/requirements.txt`
4. 端口未被占用
5. 防火墙允许相应端口

---

**最后更新**: 2026-03-14  
**维护者**: Chimera Team
