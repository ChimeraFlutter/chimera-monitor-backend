#!/usr/bin/env python3
"""
Chimera Monitor Backend - 快速启动脚本
"""

import os
import sys
import subprocess
from pathlib import Path

def main():
    """主函数"""
    # 项目根目录
    project_root = Path(__file__).parent.parent
    
    # 数据目录
    data_dir = project_root / "bin" / "data"
    
    # 确保数据目录存在
    data_dir.mkdir(parents=True, exist_ok=True)
    
    print("🚀 Starting Chimera Monitor Backend...")
    print(f"   Data Dir: {data_dir}")
    print()
    
    # Go 命令
    cmd = [
        "go", "run", "cmd/main.go",
        "-http-port", "32230",
        "-mcp-port", "32231",
        "-data-dir", str(data_dir),
        "-standalone"
    ]
    
    try:
        subprocess.run(cmd, cwd=project_root)
    except KeyboardInterrupt:
        print("\n\n🛑 Server stopped by user")
    except Exception as e:
        print(f"\n❌ Error: {e}")
        sys.exit(1)

if __name__ == "__main__":
    main()
