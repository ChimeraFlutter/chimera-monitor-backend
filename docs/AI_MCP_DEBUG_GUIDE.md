# AI MCP 联调指南 - Golang Monitor + Flutter App

## 📋 完整步骤

### 步骤 1: 启动 Golang Monitor

对 AI 说：
```
请启动 Golang Monitor Backend：
1. 调用 golang-runner 的 golang_status 检查状态
2. 如果未运行，调用 start_golang：
   - project_dir: /Users/mac/trans/repos/chimera-monitor-backend
   - args: -http-port 32230 -mcp-port 32231 -data-dir ./data -standalone
3. 等待 5 秒后调用 console_snapshot 查看日志
```

### 步骤 2: 启动 Flutter App

对 AI 说：
```
请启动 Flutter App：
1. 调用 flutter-runner 的 start_flutter：
   - project_dir: /Users/mac/trans/repos/flutter/CanXingJian2025
   - device: macos
2. 等待 10 秒
3. 调用 console_snapshot 查看日志，确认 PosMonitor 初始化成功
```

### 步骤 3: 验证连接

对 AI 说：
```
请验证 WebSocket 连接：
1. 检查 Golang 控制台，查找 "[WebSocket] Client connected"
2. 检查 Flutter 控制台，查找 "[PosMonitor] Initialized successfully"
3. 报告连接状态
```

### 步骤 4: 测试开台流程

对 AI 说：
```
现在测试开台功能：
1. 指导我在 Flutter 中执行开台操作
2. 同时观察 Golang 控制台是否有 Trace/Span 记录
3. 总结测试结果
```

## 🎬 完整的 AI 对话示例

直接复制给 AI：

```
请帮我完成 Golang Monitor + Flutter App 的联调：

【第一阶段：启动 Golang】
1. golang_status 检查是否运行
2. 未运行则 start_golang (project_dir: /Users/mac/trans/repos/chimera-monitor-backend)
3. 等待 5 秒，console_snapshot 确认启动成功

【第二阶段：启动 Flutter】
4. start_flutter (project_dir: /Users/mac/trans/repos/flutter/CanXingJian2025, device: macos)
5. 等待 10 秒，console_snapshot 确认 PosMonitor 初始化

【第三阶段：验证】
6. 检查 Golang 控制台是否有 WebSocket 连接
7. 成功后告诉我

【第四阶段：测试】
8. 指导我执行开台操作
9. 观察 Golang 控制台的 Trace 记录
10. 总结测试结果
```

## ✅ 验收标准

- Golang Monitor 启动成功
- Flutter App 启动成功
- WebSocket 连接建立
- 开台操作生成 Trace/Span 记录
- 数据库文件正确创建
