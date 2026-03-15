#!/usr/bin/env python3
"""
MCP 客户端示例 - AI 调用演示
"""

import requests
import json
import argparse
from typing import Optional


class MCPClient:
    """MCP 客户端"""
    
    def __init__(self, base_url: str = "http://localhost:32231", api_key: str = ""):
        self.base_url = base_url
        self.api_key = api_key
        self.session = requests.Session()
        self.session.headers.update({
            "X-API-Key": api_key,
            "Content-Type": "application/json"
        })
    
    def invoke(self, method: str, params: Optional[dict] = None) -> dict:
        """调用 MCP 方法"""
        payload = {
            "method": method,
            "params": params or {}
        }
        
        try:
            response = self.session.post(
                f"{self.base_url}/invoke",
                json=payload,
                timeout=30
            )
            response.raise_for_status()
            result = response.json()
            
            if result.get("success"):
                return result.get("result", {})
            else:
                print(f"❌ 调用失败：{result.get('error')}")
                return {}
                
        except requests.exceptions.RequestException as e:
            print(f"❌ 请求错误：{e}")
            return {}
    
    def get_metrics(self) -> dict:
        """获取实时系统指标"""
        return self.invoke("get_metrics")
    
    def get_process_list(self) -> list:
        """获取进程列表"""
        result = self.invoke("get_process_list")
        return result.get("processes", []) if isinstance(result, dict) else []
    
    def get_slow_requests(self, threshold: int = 1000, limit: int = 50) -> dict:
        """获取慢请求分析"""
        return self.invoke("get_slow_requests", {
            "threshold": threshold,
            "limit": limit
        })
    
    def get_alerts(self, status: str = "active") -> dict:
        """获取告警列表"""
        return self.invoke("get_alerts", {"status": status})
    
    def generate_report(self) -> str:
        """生成 Markdown 报告"""
        result = self.invoke("generate_report")
        return result.get("markdown", "") if isinstance(result, dict) else ""
    
    def query_traces(self, call_id: str = "") -> dict:
        """查询链路追踪"""
        return self.invoke("query_traces", {"callId": call_id})
    
    def list_methods(self) -> list:
        """列出所有可用方法"""
        try:
            response = self.session.get(f"{self.base_url}/methods", timeout=10)
            response.raise_for_status()
            result = response.json()
            return result.get("methods", [])
        except Exception as e:
            print(f"❌ 获取方法列表失败：{e}")
            return []


def print_metrics(client: MCPClient):
    """打印系统指标"""
    print("\n" + "=" * 60)
    print("📊 系统实时指标")
    print("=" * 60)
    
    metrics = client.get_metrics()
    if not metrics:
        print("⚠️  无法获取数据")
        return
    
    print(f"CPU 使用率：{metrics.get('cpu', 0):.1f}%")
    print(f"内存使用率：{metrics.get('memory', 0):.1f}%")
    
    network = metrics.get('network', {})
    print(f"\n网络延迟:")
    print(f"  网关：{network.get('gateway', 0)}ms")
    print(f"  DNS: {network.get('dns', 0)}ms")
    print(f"  互联网：{network.get('internet', 0)}ms")


def print_slow_requests(client: MCPClient, threshold: int = 2000, limit: int = 10):
    """打印慢请求"""
    print("\n" + "=" * 60)
    print(f"🐢 慢请求 TOP{limit} (阈值：{threshold}ms)")
    print("=" * 60)
    
    result = client.get_slow_requests(threshold=threshold, limit=limit)
    requests = result.get('requests', []) if isinstance(result, dict) else []
    
    if not requests:
        print("✅ 未发现慢请求")
        return
    
    for i, req in enumerate(requests[:limit], 1):
        duration_sec = req.get('duration', 0) / 1000
        status_icon = "✅" if req.get('status') == 'completed' else "❌"
        print(f"{i:2d}. [{req.get('type', 'N/A')}] CallID: {req.get('callId', 'N/A')}")
        print(f"    耗时：{duration_sec:.2f}s | 状态：{status_icon}")


def print_alerts(client: MCPClient):
    """打印告警"""
    print("\n" + "=" * 60)
    print("⚠️  活跃告警")
    print("=" * 60)
    
    result = client.get_alerts(status="active")
    alerts = result.get('alerts', []) if isinstance(result, dict) else []
    
    if not alerts:
        print("✅ 无活跃告警")
        return
    
    level_icons = {
        'critical': '🔴',
        'error': '🟠',
        'warning': '🟡',
        'info': '🔵'
    }
    
    for alert in alerts:
        level = alert.get('level', 'info')
        icon = level_icons.get(level, '⚪')
        print(f"{icon} [{level.upper()}] {alert.get('message', 'N/A')}")


def generate_and_print_report(client: MCPClient):
    """生成并打印报告"""
    print("\n" + "=" * 60)
    print("📄 生成诊断报告")
    print("=" * 60)
    
    markdown = client.generate_report()
    if not markdown:
        print("⚠️  无法生成报告")
        return
    
    # 打印报告（简化版）
    lines = markdown.split('\n')
    for line in lines[:30]:  # 只显示前 30 行
        print(line)
    
    if len(lines) > 30:
        print(f"... (还有 {len(lines) - 30} 行，请查看完整报告)")


def main():
    parser = argparse.ArgumentParser(description='MCP 客户端示例')
    parser.add_argument('--url', default='http://localhost:32231', help='MCP 服务器 URL')
    parser.add_argument('--api-key', default='', help='API Key')
    parser.add_argument('--action', choices=['metrics', 'slow', 'alerts', 'report', 'list'],
                       default='metrics', help='执行动作')
    parser.add_argument('--threshold', type=int, default=2000, help='慢请求阈值 (ms)')
    parser.add_argument('--limit', type=int, default=10, help='返回数量限制')
    
    args = parser.parse_args()
    
    client = MCPClient(base_url=args.url, api_key=args.api_key)
    
    # 测试连接
    print("\n🔌 正在连接 MCP 服务器...")
    methods = client.list_methods()
    
    if not methods:
        print("❌ 无法连接到 MCP 服务器")
        print(f"   URL: {args.url}")
        print(f"   请检查服务器是否运行")
        return 1
    
    print(f"✅ 连接成功！可用方法：{len(methods)}")
    for m in methods[:5]:
        print(f"   - {m.get('name')}: {m.get('description')}")
    
    # 执行指定动作
    if args.action == 'metrics':
        print_metrics(client)
    elif args.action == 'slow':
        print_slow_requests(client, args.threshold, args.limit)
    elif args.action == 'alerts':
        print_alerts(client)
    elif args.action == 'report':
        generate_and_print_report(client)
    elif args.action == 'list':
        print("\n所有可用方法:")
        for m in methods:
            print(f"  • {m['name']}: {m['description']}")
    
    return 0


if __name__ == '__main__':
    exit(main())
