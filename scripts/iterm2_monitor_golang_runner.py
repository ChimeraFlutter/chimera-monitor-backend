#!/usr/bin/env python3
"""
iTerm2 Monitor Golang Runner - 通过 iTerm2 API 控制 Golang 应用的运行工具。

功能说明：
  本脚本通过 iTerm2 的 Python API 在 iTerm2 终端中启动和控制 go run，
  支持热重载、重启、控制台截取等操作。提供两种运行模式：

  1. 交互模式（默认）：在终端中提供菜单式交互界面，手动选择操作
  2. MCP 模式：作为 MCP (Model Context Protocol) 服务器运行，
     通过 stdio JSON-RPC 接收指令，供 AI 编程助手（如 Claude Code）调用

使用方法：
  python3 iterm2_monitor_golang_runner.py          # 交互模式
  python3 iterm2_monitor_golang_runner.py --mcp    # MCP 服务器模式
  python3 iterm2_monitor_golang_runner.py --help   # 查看帮助

MCP Server 配置（添加到 claude_desktop_config.json 或 .mcp.json）：
  {
    "mcpServers": {
      "monitor-golang-runner": {
        "command": "python3",
        "args": ["/absolute/path/to/iterm2_monitor_golang_runner.py", "--mcp"]
      }
    }
  }

⚠️ 使用前必须修改以下两个常量（位于 import 语句下方）：
  GO_PROJECT_DIR  — Go 项目的绝对路径（交互模式使用）
                    当前值: "/Users/mac/trans/repos/chimera-monitor-backend"
                    请改为你自己的项目路径
  GO_CMD          — go run 命令（仅用于交互模式的提示显示）
                    当前值: "go run cmd/main.go -http-port 32230 -mcp-port 32231 -data-dir ./data -standalone"

  注意：MCP 模式下项目路径和参数通过 start_golang 工具的参数传入，不依赖这两个常量。

依赖：
  pip install iterm2
  需要 iTerm2 开启 Python API（Preferences > General > Magic > Enable Python API）

可用的 MCP 工具：
  - start_monitor_golang      启动 Go 应用（指定项目路径和参数）
  - monitor_hot_reload        热重载（需要 Air 工具）
  - monitor_restart           完全重启应用
  - monitor_console_snapshot  截取控制台输出
  - stop_monitor_golang       停止 Go 应用
  - monitor_golang_status     检查 Go 应用运行状态
"""

import argparse
import asyncio
import json
import subprocess
import sys
import threading
import iterm2

GO_PROJECT_DIR = "/Users/mac/trans/repos/chimera-monitor-backend"
GO_CMD = "go run cmd/main.go -http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone"
TAB_NAME = "Monitor Golang Runner"
STARTUP_DELAY = 5
RELOAD_DELAY = 2
RESTART_DELAY = 3
QUIT_DELAY = 2


async def get_screen_lines(session):
    """Capture visible screen content as a list of strings."""
    contents = await session.async_get_screen_contents()
    lines = []
    for i in range(contents.number_of_lines):
        line = contents.line(i).string
        if line.strip():
            lines.append(line)
    return lines


async def get_full_screen_lines(session, max_lines=500):
    """Capture screen content including scrollback buffer."""
    try:
        line_info = await session.async_get_line_info()
        total = len(line_info)
        start = max(0, total - max_lines)
        count = total - start
        contents = await session.async_get_contents(start, count)
        lines = []
        for i in range(contents.number_of_lines):
            line = contents.line(i).string
            if line.strip():
                lines.append(line)
        return lines
    except Exception:
        return await get_screen_lines(session)


async def capture_diff(session, before_lines, delay):
    """Wait, then return new lines that appeared on screen."""
    await asyncio.sleep(delay)
    after_lines = await get_screen_lines(session)
    before_set = set(before_lines)
    new_lines = [l for l in after_lines if l not in before_set]
    return new_lines


async def print_diff(new_lines, label="Console changes"):
    """Print captured diff lines."""
    if new_lines:
        print(f"\n--- {label} ({len(new_lines)} new lines) ---")
        for line in new_lines:
            print(f"  {line}")
        print("--- end ---")
    else:
        print(f"\n  (no visible changes for: {label})")


async def start_golang_in_session(session, project_dir, args=""):
    """Send cd + go run command."""
    cmd = f"cd {project_dir} && go run cmd/main.go {args}"
    await session.async_send_text(cmd + "\n")


async def start_golang(session):
    """Send cd + go run command (interactive mode)."""
    await start_golang_in_session(session, GO_PROJECT_DIR)


async def find_golang_session(app):
    """Scan all iTerm2 tabs for an existing Golang Runner session."""
    for window in app.terminal_windows:
        for tab in window.tabs:
            tab_title = await tab.async_get_variable("title")
            tab_override = await tab.async_get_variable("titleOverrideFormat")

            if TAB_NAME in str(tab_title or '') or TAB_NAME in str(tab_override or ''):
                session = tab.current_session
                try:
                    await session.async_get_screen_contents()
                    return session
                except Exception:
                    pass

            for session in tab.sessions:
                s_override = await session.async_get_variable("titleOverrideFormat")
                if TAB_NAME in str(s_override or ''):
                    try:
                        await session.async_get_screen_contents()
                        return session
                    except Exception:
                        pass
    return None


async def is_golang_running(session):
    """Check if go run is active in the session."""
    lines = await get_screen_lines(session)
    if not lines:
        return False

    last_line = lines[-1].strip()
    if (last_line.endswith('%') or last_line.endswith('$')
            or last_line.endswith('❯') or last_line.endswith('➜')):
        tail = '\n'.join(lines[-10:])
        if 'Exited' in tail or 'exit' in tail.lower():
            return False
        return False

    content = '\n'.join(lines)
    running_indicators = [
        'Chimera Monitor Backend',
        'HTTP server started',
        'WebSocket server started',
        'Scheduler started',
        'is ready',
        'listening on',
    ]
    return any(ind in content for ind in running_indicators)


async def main(connection):
    app = await iterm2.async_get_app(connection)
    window = app.current_window

    if window is None:
        print("No current window found. Please open iTerm2 first.")
        return

    session = await find_golang_session(app)

    if session is not None:
        running = await is_golang_running(session)
        if running:
            print(f"Found existing '{TAB_NAME}' tab with golang running. Reusing.")
        else:
            print(f"Found existing '{TAB_NAME}' tab but golang not running. Restarting...")
            await start_golang(session)
            print(f"Waiting {STARTUP_DELAY}s for golang to start...")
            await asyncio.sleep(STARTUP_DELAY)
        print("Ready.\n")
    else:
        tab = await window.async_create_tab()
        session = tab.current_session

        profile = iterm2.LocalWriteOnlyProfile()
        profile.set_allow_title_setting(False)
        await session.async_set_profile_properties(profile)

        await session.async_set_name(TAB_NAME)
        await tab.async_set_title(TAB_NAME)

        print(f"Starting: {GO_CMD}")
        await start_golang(session)

        print(f"Waiting {STARTUP_DELAY}s for golang to start...")
        await asyncio.sleep(STARTUP_DELAY)
        print("Ready.\n")

    while True:
        running = await is_golang_running(session)
        status = "RUNNING" if running else "STOPPED"
        print(f"--- Golang Runner [{status}] ---")
        print("  r  Restart (Ctrl+C + go run)")
        print("  s  Console snapshot")
        print("  f  Check golang status")
        print("  x  Exit script")

        loop = asyncio.get_event_loop()
        choice = await loop.run_in_executor(None, input, "> ")
        choice = choice.strip()

        if choice == "r":
            print("Restarting golang...")
            await session.async_send_text("\x03")
            await asyncio.sleep(QUIT_DELAY)
            before = await get_screen_lines(session)
            await start_golang(session)
            await asyncio.sleep(STARTUP_DELAY)
            after = await get_screen_lines(session)
            new_lines = [l for l in after if l not in set(before)]
            await print_diff(new_lines, "Restart")

        elif choice == "s":
            lines = await get_screen_lines(session)
            print(f"\n--- Console snapshot ({len(lines)} lines) ---")
            for line in lines:
                print(f"  {line}")
            print("--- end ---\n")

        elif choice == "f":
            running = await is_golang_running(session)
            if running:
                print("\n  Golang is RUNNING.\n")
            else:
                print("\n  Golang is NOT running.\n")

        elif choice == "x":
            print("Exiting script. Golang session remains open in iTerm2.")
            break

        else:
            print(f"Unknown command: {choice!r}")


# ============================================================
# MCP Server Mode
# ============================================================

MCP_TOOLS = [
    {
        "name": "start_monitor_golang",
        "description": (
            "Start a Golang app. Use this instead of running 'go run' in bash. "
            "Launches 'go run' in a dedicated iTerm2 tab with automatic process "
            "management and log capture. If the app is already running, reuses the "
            "existing session. Returns the console output so you can check for errors."
        ),
        "inputSchema": {
            "type": "object",
            "properties": {
                "project_dir": {"type": "string", "description": "Absolute path to the Go project"},
                "args": {
                    "type": "string",
                    "description": "Command line arguments for go run",
                    "default": "-http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone"
                },
            },
            "required": ["project_dir"],
        },
    },
    {
        "name": "monitor_hot_reload",
        "description": (
            "Trigger hot reload. Requires Air tool to be installed and configured. "
            "Use 'go install github.com/cosmtrek/air@latest' to install Air."
        ),
        "inputSchema": {"type": "object", "properties": {}},
    },
    {
        "name": "monitor_restart",
        "description": (
            "Fully restart the Golang app. Sends Ctrl+C to stop the current process, "
            "then launches a fresh 'go run'. Useful after code changes or when hot "
            "reload is not available."
        ),
        "inputSchema": {"type": "object", "properties": {}},
    },
    {
        "name": "monitor_console_snapshot",
        "description": (
            "Capture the current console output from the Golang runner. Use this to "
            "read logs, runtime errors, and build output without needing bash access. "
            "Returns the latest terminal content."
        ),
        "inputSchema": {
            "type": "object",
            "properties": {
                "max_lines": {
                    "type": "number",
                    "description": "Maximum number of lines to capture (default 500)",
                    "default": 500
                }
            }
        },
    },
    {
        "name": "stop_monitor_golang",
        "description": (
            "Stop the running Golang app gracefully. Sends Ctrl+C to the process "
            "for a clean shutdown."
        ),
        "inputSchema": {"type": "object", "properties": {}},
    },
    {
        "name": "monitor_golang_status",
        "description": (
            "Check whether a Golang app is currently running in the managed iTerm2 "
            "session. Returns running/stopped status."
        ),
        "inputSchema": {"type": "object", "properties": {}},
    },
]


def mcp_log(msg):
    """Log to stderr (stdout is reserved for MCP protocol)."""
    print(msg, file=sys.stderr, flush=True)


def mcp_response(id, result):
    return {"jsonrpc": "2.0", "id": id, "result": result}


def mcp_error(id, code, message):
    return {"jsonrpc": "2.0", "id": id, "error": {"code": code, "message": message}}


def mcp_tool_result(text, is_error=False):
    return {"content": [{"type": "text", "text": text}], "isError": is_error}


class MCPGolangServer:
    def __init__(self, connection):
        self.connection = connection
        self.session = None
        self.project_dir = GO_PROJECT_DIR
        self.args = "-http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone"

    async def _ensure_session(self):
        if self.session is None:
            return False, "Golang not started. Call start_golang first."
        try:
            await self.session.async_get_screen_contents()
            return True, None
        except Exception:
            self.session = None
            return False, "Golang session lost. Call start_golang again."

    async def tool_start_monitor_golang(self, args):
        project_dir = args["project_dir"]
        cmd_args = args.get("args", "-http-port 32230 -mcp-port 32231 -data-dir ./bin/data -standalone")
        self.project_dir = project_dir
        self.args = cmd_args

        app = await iterm2.async_get_app(self.connection)
        session = await find_golang_session(app)

        if session is not None:
            running = await is_golang_running(session)
            if running:
                self.session = session
                return mcp_tool_result(f"Reused existing Golang Runner tab. Golang is running.")
            else:
                self.session = session
                await start_golang_in_session(session, project_dir, cmd_args)
                await asyncio.sleep(STARTUP_DELAY)
                return mcp_tool_result(f"Found existing tab. Restarted golang in {project_dir}.")

        window = app.current_window
        if window is None:
            return mcp_tool_result("No iTerm2 window found. Open iTerm2 first.", is_error=True)

        tab = await window.async_create_tab()
        session = tab.current_session
        profile = iterm2.LocalWriteOnlyProfile()
        profile.set_allow_title_setting(False)
        await session.async_set_profile_properties(profile)
        await session.async_set_name(TAB_NAME)
        await tab.async_set_title(TAB_NAME)

        await start_golang_in_session(session, project_dir, cmd_args)
        await asyncio.sleep(STARTUP_DELAY)
        self.session = session
        return mcp_tool_result(f"Created new tab. Golang started in {project_dir}.")

    async def tool_monitor_hot_reload(self, _args):
        ok, err = await self._ensure_session()
        if not ok:
            return mcp_tool_result(err, is_error=True)
        before = await get_screen_lines(self.session)
        # For Air: touch a file to trigger reload
        await self.session.async_send_text("touch cmd/main.go\n")
        await asyncio.sleep(RELOAD_DELAY)
        after = await get_screen_lines(self.session)
        new_lines = [l for l in after if l not in set(before)]
        return mcp_tool_result("Hot reload triggered.\n" + "\n".join(new_lines[-20:]))

    async def tool_monitor_restart(self, _args):
        ok, err = await self._ensure_session()
        if not ok:
            return mcp_tool_result(err, is_error=True)
        await self.session.async_send_text("\x03")
        await asyncio.sleep(QUIT_DELAY)
        await start_golang_in_session(self.session, self.project_dir, self.args)
        await asyncio.sleep(STARTUP_DELAY)
        return mcp_tool_result("Golang restarted.")

    async def tool_monitor_console_snapshot(self, args):
        ok, err = await self._ensure_session()
        if not ok:
            return mcp_tool_result(err, is_error=True)
        max_lines = args.get("max_lines", 500)
        lines = await get_full_screen_lines(self.session, max_lines=max_lines)
        return mcp_tool_result("\n".join(lines))

    async def tool_stop_monitor_golang(self, _args):
        ok, err = await self._ensure_session()
        if not ok:
            return mcp_tool_result(err, is_error=True)
        await self.session.async_send_text("\x03")
        self.session = None
        return mcp_tool_result("Golang stopped.")

    async def tool_monitor_golang_status(self, _args):
        if self.session is None:
            app = await iterm2.async_get_app(self.connection)
            session = await find_golang_session(app)
            if session is None:
                return mcp_tool_result("No Golang Runner tab found. Golang is NOT running.")
            self.session = session

        ok, _ = await self._ensure_session()
        if not ok:
            return mcp_tool_result("Golang Runner tab lost. Golang is NOT running.")

        running = await is_golang_running(self.session)
        if running:
            return mcp_tool_result("Golang is RUNNING.")
        else:
            return mcp_tool_result("Golang Runner tab exists but Golang is NOT running.")

    async def handle_message(self, msg):
        method = msg.get("method")
        msg_id = msg.get("id")
        params = msg.get("params", {})

        if method == "initialize":
            return mcp_response(msg_id, {
                "protocolVersion": "2024-11-05",
                "capabilities": {"tools": {}},
                "serverInfo": {"name": "golang-runner", "version": "1.0.0"},
            })

        if method == "notifications/initialized":
            return None

        if method == "tools/list":
            return mcp_response(msg_id, {"tools": MCP_TOOLS})

        if method == "tools/call":
            name = params.get("name")
            args = params.get("arguments", {})
            handler = getattr(self, f"tool_{name}", None)
            if handler is None:
                return mcp_error(msg_id, -32601, f"Unknown tool: {name}")
            try:
                result = await handler(args)
                return mcp_response(msg_id, result)
            except Exception as e:
                return mcp_response(msg_id, mcp_tool_result(str(e), is_error=True))

        if method == "ping":
            return mcp_response(msg_id, {})

        if msg_id is not None:
            return mcp_error(msg_id, -32601, f"Unknown method: {method}")
        return None


async def main_mcp(connection):
    """MCP server mode - stdio JSON-RPC."""
    server = MCPGolangServer(connection)

    loop = asyncio.get_event_loop()
    queue = asyncio.Queue()

    def stdin_reader():
        for line in sys.stdin:
            line = line.strip()
            if line:
                loop.call_soon_threadsafe(queue.put_nowait, line)
        loop.call_soon_threadsafe(queue.put_nowait, None)

    thread = threading.Thread(target=stdin_reader, daemon=True)
    thread.start()
    mcp_log("Golang Runner MCP server started (stdio).")

    while True:
        line = await queue.get()
        if line is None:
            mcp_log("stdin closed, exiting.")
            break
        try:
            msg = json.loads(line)
        except json.JSONDecodeError as e:
            mcp_log(f"Invalid JSON: {e}")
            continue
        mcp_log(f"<- {msg.get('method', '?')}")
        response = await server.handle_message(msg)
        if response is not None:
            out = json.dumps(response)
            sys.stdout.write(out + "\n")
            sys.stdout.flush()
            mcp_log(f"-> {msg.get('method', '?')} ok")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="iTerm2 Golang Runner")
    parser.add_argument("--mcp", action="store_true", help="Run as MCP server")
    args = parser.parse_args()

    if args.mcp:
        iterm2.run_until_complete(main_mcp)
    else:
        iterm2.run_until_complete(main)
