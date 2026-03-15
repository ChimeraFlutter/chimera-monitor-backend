# 更新日志

## 2026-03-13 - 数据目录变更 + 移除 Shell 脚本

### 变更内容

1. **数据目录从 `./data` 改为 `./bin/data`**
   - 更符合 Go 项目惯例（build artifacts 放在 bin 目录）

2. **移除所有 Shell 脚本，只保留 Python**
   - ❌ 删除：`run.sh`
   - ❌ 删除：`run_and_test.sh`
   - ✅ 新增：`scripts/run.py`

### 影响的文件

1. **scripts/iterm2_monitor_golang_runner.py**
   - `GO_CMD` 常量：`-data-dir ./bin/data`
   - MCP 工具默认参数：`-data-dir ./bin/data`
   - `MCPGolangServer.args`: `-data-dir ./bin/data`

2. **scripts/run.py** (新增)
   - Python 启动脚本
   - 自动创建 `bin/data` 目录
   - 跨平台支持（macOS/Linux/Windows）

3. **QUICK_START.md**
   - 所有示例更新为 `./bin/data`
   - 启动方式改为 Python 脚本

### 使用方法

#### Python 脚本启动（推荐）

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend
python3 scripts/run.py
```

#### 直接启动

```bash
cd /Users/mac/trans/repos/chimera-monitor-backend
go run cmd/main.go -http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone
```

#### MCP 工具调用

```json
{
  "method": "tools/call",
  "params": {
    "name": "start_monitor_golang",
    "arguments": {
      "project_dir": "/Users/mac/trans/repos/chimera-monitor-backend",
      "args": "-http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone"
    }
  }
}
```

### 迁移步骤

如果你之前使用过旧的数据目录：

```bash
# 1. 停止所有运行中的进程
pkill -f "go run cmd/main.go"

# 2. 移动旧数据到新位置（可选）
mv data bin/data

# 3. 清理旧目录
rm -rf data

# 4. 使用新命令启动
python3 scripts/run.py
```

### 新的目录结构

```
chimera-monitor-backend/
├── bin/
│   └── data/              # 数据目录
│       ├── dbs/           # SQLite 数据库
│       └── logs/          # JSON Lines 日志
├── build/                 # 构建输出
├── cmd/                   # 应用程序入口
├── core/                  # 核心业务逻辑
├── ffi/                   # FFI 接口
├── http/                  # HTTP/WebSocket 服务器
├── scripts/               # Python 脚本
│   ├── run.py            # 快速启动
│   ├── build.py          # 构建脚本
│   ├── test.py           # 测试脚本
│   └── iterm2_monitor_golang_runner.py  # MCP 服务器
├── storage/               # 存储层
├── go.mod
├── README.md
└── QUICK_START.md
```
