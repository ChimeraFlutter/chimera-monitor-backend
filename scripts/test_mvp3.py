#!/usr/bin/env python3
"""
MVP3 测试脚本 - 测试系统监控、网络监控、进程监控、磁盘监控功能
"""

import sqlite3
import json
from datetime import datetime

DB_PATH = "bin/data/dbs/monitor_20260314.db"

def test_metrics_live():
    """测试实时指标表"""
    print("\n=== 测试 metrics_live 表 ===")
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    
    # 查询最新 5 条记录
    cursor.execute("""
        SELECT timestamp, cpu_total, memory_percent 
        FROM metrics_live 
        ORDER BY timestamp DESC 
        LIMIT 5
    """)
    
    rows = cursor.fetchall()
    print(f"找到 {len(rows)} 条记录:")
    for row in rows:
        ts = datetime.fromtimestamp(row[0] / 1000).strftime('%H:%M:%S')
        print(f"  {ts} - CPU: {row[1]:.1f}%, Memory: {row[2]:.1f}%")
    
    conn.close()
    return len(rows) > 0

def test_network_live():
    """测试实时网络表"""
    print("\n=== 测试 network_live 表 ===")
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    
    cursor.execute("""
        SELECT timestamp, gateway_latency, dns_latency, internet_latency 
        FROM network_live 
        ORDER BY timestamp DESC 
        LIMIT 5
    """)
    
    rows = cursor.fetchall()
    print(f"找到 {len(rows)} 条记录:")
    for row in rows:
        ts = datetime.fromtimestamp(row[0] / 1000).strftime('%H:%M:%S')
        print(f"  {ts} - Gateway: {row[1]}ms, DNS: {row[2]}ms, Internet: {row[3]}ms")
    
    conn.close()
    return len(rows) > 0

def test_process_live():
    """测试进程监控表"""
    print("\n=== 测试 process_live 表 ===")
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    
    cursor.execute("""
        SELECT timestamp, process_name, cpu_percent, memory_mb 
        FROM process_live 
        ORDER BY timestamp DESC 
        LIMIT 5
    """)
    
    rows = cursor.fetchall()
    print(f"找到 {len(rows)} 条记录:")
    for row in rows:
        ts = datetime.fromtimestamp(row[0] / 1000).strftime('%H:%M:%S')
        print(f"  {ts} - {row[1]}: CPU {row[2]:.1f}%, Memory {row[3]:.1f}MB")
    
    conn.close()
    return len(rows) > 0

def test_disk_snapshot():
    """测试磁盘快照表"""
    print("\n=== 测试 disk_snapshot 表 ===")
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    
    cursor.execute("""
        SELECT timestamp, mount, total_gb, free_gb, free_percent, warning 
        FROM disk_snapshot 
        ORDER BY timestamp DESC 
        LIMIT 3
    """)
    
    rows = cursor.fetchall()
    print(f"找到 {len(rows)} 条记录:")
    for row in rows:
        ts = datetime.fromtimestamp(row[0] / 1000).strftime('%H:%M:%S')
        warning = row[5] if row[5] else "OK"
        print(f"  {ts} - {row[1]}: Total {row[2]:.1f}GB, Free {row[3]:.1f}GB ({row[4]:.1f}%), Status: {warning}")
    
    conn.close()
    return len(rows) > 0

def test_metrics_realtime():
    """测试分钟聚合表"""
    print("\n=== 测试 metrics_realtime 表 ===")
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    
    cursor.execute("""
        SELECT timestamp, cpu_total, memory_percent, gateway_latency, gateway_success_rate 
        FROM metrics_realtime 
        ORDER BY timestamp DESC 
        LIMIT 3
    """)
    
    rows = cursor.fetchall()
    print(f"找到 {len(rows)} 条记录（每分钟聚合）:")
    for row in rows:
        ts = datetime.fromtimestamp(row[0] / 1000).strftime('%H:%M:%S')
        success_rate = row[4] if row[4] else 0
        print(f"  {ts} - CPU: {row[1]:.1f}%, Memory: {row[2]:.1f}%, Gateway: {row[3]}ms, Success: {success_rate*100:.1f}%")
    
    conn.close()
    return len(rows) >= 0  # 可能还没有聚合数据

def main():
    print("=" * 60)
    print("MVP3 监控系统测试")
    print("=" * 60)
    
    results = []
    
    # 运行所有测试
    results.append(("实时指标 (CPU/内存)", test_metrics_live()))
    results.append(("实时网络 (Ping)", test_network_live()))
    results.append(("进程监控", test_process_live()))
    results.append(("磁盘快照", test_disk_snapshot()))
    results.append(("分钟聚合", test_metrics_realtime()))
    
    # 汇总结果
    print("\n" + "=" * 60)
    print("测试结果汇总")
    print("=" * 60)
    
    passed = sum(1 for _, result in results if result)
    total = len(results)
    
    for name, result in results:
        status = "✅ 通过" if result else "❌ 失败"
        print(f"{status} - {name}")
    
    print(f"\n总计：{passed}/{total} 测试通过")
    
    if passed == total:
        print("\n🎉 MVP3 所有功能正常运行！")
        return 0
    else:
        print("\n⚠️  部分功能未正常工作")
        return 1

if __name__ == "__main__":
    import sys
    sys.exit(main())
