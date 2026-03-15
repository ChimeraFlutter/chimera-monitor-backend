#!/usr/bin/env python3
"""
边缘监控平台启动脚本
替代 shell 脚本的 Python 实现
"""

import os
import sys
import subprocess
import argparse
from pathlib import Path


def parse_args():
    """解析命令行参数"""
    parser = argparse.ArgumentParser(description='边缘监控平台启动脚本')
    
    parser.add_argument(
        '--http-port',
        type=int,
        default=32230,
        help='HTTP 服务器端口 (默认：32230)'
    )
    
    parser.add_argument(
        '--mcp-port',
        type=int,
        default=32231,
        help='MCP 服务器端口 (默认：32231)'
    )
    
    parser.add_argument(
        '--data-dir',
        type=str,
        default='./bin/data',
        help='数据目录 (默认：./bin/data)'
    )
    
    parser.add_argument(
        '--api-key',
        type=str,
        default='',
        help='MCP API Key (留空则自动生成)'
    )
    
    parser.add_argument(
        '--standalone',
        action='store_true',
        default=True,
        help='独立运行模式 (默认：True)'
    )
    
    parser.add_argument(
        '--build',
        action='store_true',
        help='先编译再运行'
    )
    
    parser.add_argument(
        '--watch',
        action='store_true',
        help='监听文件变化自动重启 (开发模式)'
    )
    
    return parser.parse_args()


def ensure_directories(data_dir: str):
    """确保数据目录存在"""
    dirs = [
        data_dir,
        os.path.join(data_dir, 'logs'),
        os.path.join(data_dir, 'dbs'),
    ]
    
    for dir_path in dirs:
        Path(dir_path).mkdir(parents=True, exist_ok=True)
        print(f"✅ 确保目录存在：{dir_path}")


def build_project():
    """编译项目"""
    print("\n🔨 开始编译项目...")
    
    cmd = ['go', 'build', '-o', 'bin/monitor', './cmd/main.go']
    
    try:
        subprocess.run(cmd, check=True, cwd=Path(__file__).parent.parent)
        print("✅ 编译成功")
        return True
    except subprocess.CalledProcessError as e:
        print(f"❌ 编译失败：{e}")
        return False
    except FileNotFoundError:
        print("❌ 未找到 Go 编译器，请先安装 Go")
        return False


def run_monitor(args):
    """运行监控服务"""
    cmd = [
        './bin/monitor',
        '--http-port', str(args.http_port),
        '--mcp-port', str(args.mcp_port),
        '--data-dir', args.data_dir,
    ]
    
    if args.api_key:
        cmd.extend(['--api-key', args.api_key])
    
    if args.standalone:
        cmd.append('--standalone')
    
    print(f"\n🚀 启动命令：{' '.join(cmd)}")
    print("=" * 60)
    
    try:
        # 在 macOS/Linux 上使用 exec 替换当前进程
        os.execvp(cmd[0], cmd)
    except FileNotFoundError:
        print("❌ 未找到可执行文件，请先运行 --build")
        sys.exit(1)


def watch_and_restart(args):
    """监听文件变化并自动重启"""
    import time
    try:
        from watchdog.observers import Observer
        from watchdog.events import FileSystemEventHandler
    except ImportError:
        print("❌ 需要安装 watchdog: pip3 install watchdog")
        print("   或者不使用 --watch 参数")
        sys.exit(1)
    
    class GoFileEventHandler(FileSystemEventHandler):
        def __init__(self, cmd):
            self.cmd = cmd
            self.process = None
            self.last_modified = time.time()
            
        def on_modified(self, event):
            if event.src_path.endswith('.go'):
                current_time = time.time()
                # 防止频繁重启（至少间隔 2 秒）
                if current_time - self.last_modified < 2:
                    return
                    
                self.last_modified = current_time
                print(f"\n📝 检测到文件变化：{event.src_path}")
                
                # 停止旧进程
                if self.process and self.process.poll() is None:
                    print("⏹️  停止旧进程...")
                    self.process.terminate()
                    self.process.wait()
                
                # 重新编译
                print("🔨 重新编译...")
                build_cmd = ['go', 'build', '-o', 'bin/monitor', './cmd/main.go']
                try:
                    subprocess.run(build_cmd, check=True, cwd=Path(__file__).parent.parent)
                    print("✅ 编译成功")
                    
                    # 启动新进程
                    print("▶️  启动新进程...")
                    self.process = subprocess.Popen(self.cmd)
                    
                except subprocess.CalledProcessError as e:
                    print(f"❌ 编译失败：{e}")
    
    cmd = [
        './bin/monitor',
        '--http-port', str(args.http_port),
        '--mcp-port', str(args.mcp_port),
        '--data-dir', args.data_dir,
    ]
    
    if args.api_key:
        cmd.extend(['--api-key', args.api_key])
    
    if args.standalone:
        cmd.append('--standalone')
    
    # 先编译一次
    build_project()
    
    # 启动进程
    process = subprocess.Popen(cmd)
    
    # 设置文件监听
    event_handler = GoFileEventHandler(cmd)
    observer = Observer()
    observer.schedule(event_handler, path='.', recursive=True)
    observer.start()
    
    print("\n👀 监听文件变化中... (Ctrl+C 停止)")
    
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\n⏹️  停止监听...")
        observer.stop()
        process.terminate()
        observer.join()
        process.wait()


def main():
    """主函数"""
    args = parse_args()
    
    print("\n" + "=" * 60)
    print("🏢 边缘监控平台启动脚本")
    print("=" * 60)
    print(f"   HTTP 端口：{args.http_port}")
    print(f"   MCP 端口：{args.mcp_port}")
    print(f"   数据目录：{args.data_dir}")
    print(f"   运行模式：{'独立模式' if args.standalone else 'FFI 模式'}")
    
    if args.watch:
        print(f"   监听模式：✅ 开启")
    
    # 确保数据目录存在
    ensure_directories(args.data_dir)
    
    # 如果需要编译
    if args.build or not Path('./bin/monitor').exists():
        if not build_project():
            sys.exit(1)
    
    # 如果是监听模式
    if args.watch:
        watch_and_restart(args)
    else:
        # 直接运行
        run_monitor(args)


if __name__ == '__main__':
    main()
