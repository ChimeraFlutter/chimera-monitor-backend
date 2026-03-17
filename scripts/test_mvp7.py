#!/usr/bin/env python3
"""
MVP7 验收测试脚本
测试 Web 前端 API + MCP Server 所有端点
仅使用 Python 标准库，无需安装第三方依赖

用法:
    python3 scripts/test_mvp7.py
    python3 scripts/test_mvp7.py --http-port 32230 --mcp-port 32231 --api-key your-key
"""

import argparse
import json
import sys
import urllib.request
import urllib.error
import urllib.parse

# 默认配置
DEFAULT_HTTP_PORT = 32230
DEFAULT_MCP_PORT = 32231
DEFAULT_API_KEY = "chimera-monitor-default-key"

# 统计
passed = 0
failed = 0
errors = []


def http_get(url: str, headers: dict = None, timeout: int = 5) -> tuple:
    """发送 GET 请求，返回 (status_code, json_data)"""
    req = urllib.request.Request(url, method='GET')
    if headers:
        for k, v in headers.items():
            req.add_header(k, v)
    try:
        resp = urllib.request.urlopen(req, timeout=timeout)
        data = json.loads(resp.read().decode('utf-8'))
        return resp.status, data
    except urllib.error.HTTPError as e:
        try:
            data = json.loads(e.read().decode('utf-8'))
        except Exception:
            data = {}
        return e.code, data


def http_post(url: str, body: dict, headers: dict = None, timeout: int = 5) -> tuple:
    """发送 POST 请求，返回 (status_code, json_data)"""
    payload = json.dumps(body).encode('utf-8')
    req = urllib.request.Request(url, data=payload, method='POST')
    req.add_header('Content-Type', 'application/json')
    if headers:
        for k, v in headers.items():
            req.add_header(k, v)
    try:
        resp = urllib.request.urlopen(req, timeout=timeout)
        data = json.loads(resp.read().decode('utf-8'))
        return resp.status, data
    except urllib.error.HTTPError as e:
        try:
            data = json.loads(e.read().decode('utf-8'))
        except Exception:
            data = {}
        return e.code, data


def test(name: str, func, *args, **kwargs):
    """执行单个测试"""
    global passed, failed
    try:
        result = func(*args, **kwargs)
        if result:
            passed += 1
            print(f"  ✅ {name}")
        else:
            failed += 1
            errors.append(name)
            print(f"  ❌ {name}")
    except Exception as e:
        failed += 1
        errors.append(f"{name}: {e}")
        print(f"  ❌ {name} - Error: {e}")


# === HTTP API 测试 ===

def test_health(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/health")
    return status == 200 and data.get("status") == "ok"


def test_login_success(base_url: str) -> bool:
    status, data = http_post(f"{base_url}/api/auth/login",
                             {"username": "admin", "password": "chimera2025"})
    return status == 200 and "token" in data and data.get("username") == "admin"


def test_login_fail(base_url: str) -> bool:
    status, _ = http_post(f"{base_url}/api/auth/login",
                          {"username": "admin", "password": "wrong"})
    return status == 401


def test_system_metrics(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/api/metrics/system")
    return (status == 200
            and "cpu" in data
            and "memory" in data
            and "disk" in data
            and "network" in data)


def test_realtime_metrics(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/api/metrics/realtime")
    return status == 200 and "metrics" in data and "network" in data


def test_process_list(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/api/process/list")
    return (status == 200
            and "processes" in data
            and len(data["processes"]) > 0)


def test_slow_requests(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/api/traces/slow?threshold=1000&limit=10")
    return status == 200 and "requests" in data and "total" in data


def test_traces_query(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/api/traces?limit=10")
    return status == 200 and "traces" in data and "total" in data


def test_alerts_query(base_url: str) -> bool:
    status, data = http_get(f"{base_url}/api/alerts?status=active")
    return status == 200 and "alerts" in data and "total" in data


def test_generate_report(base_url: str) -> bool:
    status, data = http_post(f"{base_url}/api/report/generate", {}, timeout=10)
    return (status == 200
            and "markdown" in data
            and len(data["markdown"]) > 100
            and "核心指标" in data["markdown"])


# === MCP Server 测试 ===

def test_mcp_methods(mcp_url: str, api_key: str) -> bool:
    status, data = http_get(f"{mcp_url}/methods", headers={"X-API-Key": api_key})
    return (status == 200
            and "methods" in data
            and len(data["methods"]) >= 6)


def test_mcp_auth_fail(mcp_url: str) -> bool:
    status, _ = http_get(f"{mcp_url}/methods", headers={"X-API-Key": "wrong-key"})
    return status == 401


def test_mcp_get_metrics(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "get_metrics", "id": 1},
                             headers={"X-API-Key": api_key})
    result = data.get("result", {})
    return (status == 200
            and "cpu" in result
            and "memory" in result
            and "disk" in result)


def test_mcp_get_process_list(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "get_process_list", "id": 2},
                             headers={"X-API-Key": api_key})
    result = data.get("result", {})
    return (status == 200
            and "processes" in result
            and len(result["processes"]) > 0)


def test_mcp_get_slow_requests(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "get_slow_requests",
                              "params": {"threshold": 1000, "limit": 10},
                              "id": 3},
                             headers={"X-API-Key": api_key})
    result = data.get("result", {})
    return status == 200 and "requests" in result


def test_mcp_get_alerts(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "get_alerts",
                              "params": {"status": "active"},
                              "id": 4},
                             headers={"X-API-Key": api_key})
    result = data.get("result", {})
    return status == 200 and "alerts" in result


def test_mcp_generate_report(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "generate_report",
                              "params": {},
                              "id": 5},
                             headers={"X-API-Key": api_key},
                             timeout=10)
    result = data.get("result", {})
    return (status == 200
            and "markdown" in result
            and len(result["markdown"]) > 100)


def test_mcp_query_traces(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "query_traces",
                              "params": {"limit": 5},
                              "id": 6},
                             headers={"X-API-Key": api_key})
    result = data.get("result", {})
    return status == 200 and "traces" in result


def test_mcp_invalid_method(mcp_url: str, api_key: str) -> bool:
    status, data = http_post(f"{mcp_url}/invoke",
                             {"method": "nonexistent", "id": 99},
                             headers={"X-API-Key": api_key})
    return status == 200 and data.get("error") is not None


def check_service(url: str, headers: dict = None) -> bool:
    """检查服务是否可用"""
    try:
        http_get(url, headers=headers, timeout=3)
        return True
    except Exception:
        return False


def main():
    parser = argparse.ArgumentParser(description="MVP7 验收测试")
    parser.add_argument("--http-port", type=int, default=DEFAULT_HTTP_PORT)
    parser.add_argument("--mcp-port", type=int, default=DEFAULT_MCP_PORT)
    parser.add_argument("--api-key", type=str, default=DEFAULT_API_KEY)
    args = parser.parse_args()

    base_url = f"http://localhost:{args.http_port}"
    mcp_url = f"http://localhost:{args.mcp_port}"

    print(f"\n{'='*60}")
    print(f"  MVP7 验收测试")
    print(f"  HTTP: {base_url}")
    print(f"  MCP:  {mcp_url}")
    print(f"{'='*60}\n")

    # 检查服务是否可用
    print("[1/3] 检查服务连接...\n")

    http_ok = check_service(f"{base_url}/health")
    mcp_ok = check_service(f"{mcp_url}/methods", headers={"X-API-Key": args.api_key})

    if http_ok:
        print(f"  ✅ HTTP 服务可用 ({base_url})")
    else:
        print(f"  ⚠️  HTTP 服务不可用 ({base_url})，跳过 HTTP API 测试")

    if mcp_ok:
        print(f"  ✅ MCP 服务可用 ({mcp_url})")
    else:
        print(f"  ⚠️  MCP 服务不可用 ({mcp_url})，跳过 MCP 测试")

    if not http_ok and not mcp_ok:
        print(f"\n❌ 两个服务都不可用，请先启动后端：")
        print(f"   python3 scripts/start.py --standalone --api-key {args.api_key}")
        sys.exit(1)

    # HTTP API 测试
    if http_ok:
        print(f"\n[2/3] HTTP API 测试...\n")
        test("健康检查", test_health, base_url)
        test("登录成功", test_login_success, base_url)
        test("登录失败", test_login_fail, base_url)
        test("系统指标", test_system_metrics, base_url)
        test("实时指标", test_realtime_metrics, base_url)
        test("进程列表", test_process_list, base_url)
        test("慢请求查询", test_slow_requests, base_url)
        test("Trace 查询", test_traces_query, base_url)
        test("告警查询", test_alerts_query, base_url)
        test("报告生成", test_generate_report, base_url)

    # MCP Server 测试
    if mcp_ok:
        print(f"\n[3/3] MCP Server 测试...\n")
        test("方法列表", test_mcp_methods, mcp_url, args.api_key)
        test("认证失败", test_mcp_auth_fail, mcp_url)
        test("get_metrics", test_mcp_get_metrics, mcp_url, args.api_key)
        test("get_process_list", test_mcp_get_process_list, mcp_url, args.api_key)
        test("get_slow_requests", test_mcp_get_slow_requests, mcp_url, args.api_key)
        test("get_alerts", test_mcp_get_alerts, mcp_url, args.api_key)
        test("generate_report", test_mcp_generate_report, mcp_url, args.api_key)
        test("query_traces", test_mcp_query_traces, mcp_url, args.api_key)
        test("无效方法处理", test_mcp_invalid_method, mcp_url, args.api_key)

    # 结果汇总
    total = passed + failed
    print(f"\n{'='*60}")
    print(f"  测试结果: {passed}/{total} 通过")
    if failed > 0:
        print(f"  失败用例:")
        for e in errors:
            print(f"    - {e}")
    print(f"{'='*60}\n")

    sys.exit(0 if failed == 0 else 1)


if __name__ == "__main__":
    main()
