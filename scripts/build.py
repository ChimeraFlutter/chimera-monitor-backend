#!/usr/bin/env python3
"""
Chimera Monitor Backend 构建脚本
支持跨平台编译：macOS, Windows, Linux
"""

import os
import sys
import subprocess
import platform
from pathlib import Path

# 项目根目录
PROJECT_ROOT = Path(__file__).parent.parent
OUTPUT_DIR = PROJECT_ROOT / "build"

def run_command(cmd: list, cwd: Path = None) -> bool:
    """运行命令并返回是否成功"""
    print(f"🔨 Running: {' '.join(cmd)}")
    try:
        result = subprocess.run(cmd, cwd=cwd or PROJECT_ROOT, check=True)
        return result.returncode == 0
    except subprocess.CalledProcessError as e:
        print(f"❌ Command failed: {e}")
        return False

def build_standalone() -> bool:
    """构建独立服务器"""
    print("\n📦 Building standalone server...")
    
    output_name = "chimera-monitor"
    if platform.system() == "Windows":
        output_name += ".exe"
    
    cmd = ["go", "build", "-o", str(OUTPUT_DIR / output_name), "./cmd"]
    return run_command(cmd)

def build_ffi_macos() -> bool:
    """构建 macOS FFI 动态库"""
    print("\n📦 Building FFI library for macOS...")
    
    env = os.environ.copy()
    env["CGO_ENABLED"] = "1"
    env["GOOS"] = "darwin"
    env["GOARCH"] = "amd64"
    
    cmd = [
        "go", "build",
        "-o", str(OUTPUT_DIR / "libchimera_monitor.dylib"),
        "-buildmode=c-shared",
        "./ffi"
    ]
    return run_command(cmd, cwd=PROJECT_ROOT)

def build_ffi_windows() -> bool:
    """构建 Windows FFI DLL"""
    print("\n📦 Building FFI library for Windows...")
    
    # 检查是否有 mingw 编译器
    mingw_cc = None
    if platform.system() == "Darwin":  # macOS
        # 尝试常见的 mingw 路径
        possible_paths = [
            "/usr/local/bin/x86_64-w64-mingw32-gcc",
            "/opt/homebrew/bin/x86_64-w64-mingw32-gcc",
            "/usr/bin/x86_64-w64-mingw32-gcc",
        ]
        for path in possible_paths:
            if os.path.exists(path):
                mingw_cc = path
                break
    
    if not mingw_cc:
        print("⚠️  Skipping Windows build (mingw compiler not found)")
        print("   Install with: brew install mingw-w64 (macOS)")
        return True  # 不算失败，只是跳过
    
    env = os.environ.copy()
    env["CGO_ENABLED"] = "1"
    env["GOOS"] = "windows"
    env["GOARCH"] = "amd64"
    env["CC"] = mingw_cc
    
    cmd = [
        "go", "build",
        "-o", str(OUTPUT_DIR / "chimera_monitor.dll"),
        "-buildmode=c-shared",
        "./ffi"
    ]
    return run_command(cmd, cwd=PROJECT_ROOT)

def build_ffi_linux() -> bool:
    """构建 Linux FFI 共享库"""
    print("\n📦 Building FFI library for Linux...")
    
    env = os.environ.copy()
    env["CGO_ENABLED"] = "1"
    env["GOOS"] = "linux"
    env["GOARCH"] = "amd64"
    
    cmd = [
        "go", "build",
        "-o", str(OUTPUT_DIR / "libchimera_monitor.so"),
        "-buildmode=c-shared",
        "./ffi"
    ]
    return run_command(cmd, cwd=PROJECT_ROOT)

def build_all():
    """构建所有目标"""
    print("📦 Building all targets...\n")
    
    results = []
    
    # Standalone
    results.append(("Standalone Server", build_standalone()))
    
    # macOS FFI
    results.append(("macOS FFI Library", build_ffi_macos()))
    
    # Windows FFI
    results.append(("Windows FFI DLL", build_ffi_windows()))
    
    # Linux FFI
    results.append(("Linux FFI Shared Library", build_ffi_linux()))
    
    # 打印结果摘要
    print("\n" + "="*60)
    print("Build Summary:")
    print("="*60)
    for name, success in results:
        status = "✅ Success" if success else "❌ Failed"
        print(f"{status}: {name}")
    print("="*60)
    
    # 检查是否有失败的
    if not all(success for _, success in results):
        print("\n⚠️  Some builds failed!")
        return False
    
    print("\n🎉 All builds completed successfully!")
    return True

def main():
    """主函数"""
    if len(sys.argv) > 1:
        build_type = sys.argv[1]
    else:
        build_type = "all"
    
    # 确保输出目录存在
    OUTPUT_DIR.mkdir(exist_ok=True)
    
    print("="*60)
    print("Chimera Monitor Backend Build Script")
    print("="*60)
    print(f"Project Root: {PROJECT_ROOT}")
    print(f"Output Dir: {OUTPUT_DIR}")
    print(f"Build Type: {build_type}")
    print(f"Platform: {platform.system()} ({platform.machine()})")
    print("="*60)
    
    success = False
    
    if build_type == "standalone":
        success = build_standalone()
    elif build_type == "ffi-macos":
        success = build_ffi_macos()
    elif build_type == "ffi-windows":
        success = build_ffi_windows()
    elif build_type == "ffi-linux":
        success = build_ffi_linux()
    elif build_type == "all":
        success = build_all()
    else:
        print(f"❌ Unknown build type: {build_type}")
        print("\nUsage:")
        print(f"  python {sys.argv[0]} [standalone|ffi-macos|ffi-windows|ffi-linux|all]")
        sys.exit(1)
    
    sys.exit(0 if success else 1)

if __name__ == "__main__":
    main()
