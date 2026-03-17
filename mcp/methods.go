package mcp

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"chimera-monitor-backend/native/windows"
	"chimera-monitor-backend/storage"
)

// dispatchMethod 分发 MCP 方法调用
func dispatchMethod(method string, params map[string]interface{}) (interface{}, error) {
	switch method {
	case "get_metrics":
		return getMetrics()
	case "get_process_list":
		return getProcessList()
	case "get_slow_requests":
		return getSlowRequests(params)
	case "get_alerts":
		return getAlerts(params)
	case "generate_report":
		return generateReport(params)
	case "query_traces":
		return queryTraces(params)
	default:
		return nil, fmt.Errorf("method not found: %s", method)
	}
}

// --- 方法实现 ---

// getMetrics 获取系统实时指标
func getMetrics() (interface{}, error) {
	// CPU
	cpuTotal := windows.GetCPUTotalPercent()
	cpuCores := windows.GetCPUCoreCount()

	// 内存
	memTotal, memUsed, memFree, memPercent := windows.GetMemoryInfo()

	// 磁盘
	disks := windows.GetAllDisks()
	diskInfos := make([]map[string]interface{}, 0, len(disks))
	for _, d := range disks {
		diskInfos = append(diskInfos, map[string]interface{}{
			"mount":       d.Mount,
			"totalGB":     d.TotalGB,
			"freeGB":      d.FreeGB,
			"freePercent": d.FreePercent,
		})
	}

	// 网络（从最新实时数据获取）
	var gwLatency, dnsLatency, inetLatency int
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.QueryRow(`
			SELECT gateway_latency, dns_latency, internet_latency
			FROM network_live
			ORDER BY timestamp DESC LIMIT 1
		`).Scan(&gwLatency, &dnsLatency, &inetLatency)
	}

	return map[string]interface{}{
		"cpu": map[string]interface{}{
			"total": cpuTotal,
			"cores": cpuCores,
		},
		"memory": map[string]interface{}{
			"totalBytes": memTotal,
			"usedBytes":  memUsed,
			"freeBytes":  memFree,
			"percent":    memPercent,
		},
		"disk": diskInfos,
		"network": map[string]interface{}{
			"gatewayLatency":  gwLatency,
			"dnsLatency":      dnsLatency,
			"internetLatency": inetLatency,
		},
		"timestamp": time.Now().UnixMilli(),
	}, nil
}

// getProcessList 获取监控进程列表
func getProcessList() (interface{}, error) {
	// 监控的进程列表
	processNames := []string{
		"CXJPos.exe",
		"CXJBackend.exe",
		"nginx.exe",
		"mysqld.exe",
	}

	processList := make([]map[string]interface{}, 0, len(processNames))
	for _, name := range processNames {
		stats := windows.GetProcessStats(name)
		processList = append(processList, map[string]interface{}{
			"name":       name,
			"exists":     stats.Exists,
			"cpuPercent": stats.CPUPercent,
			"memoryMB":   stats.MemoryMB,
			"threads":    stats.Threads,
			"uptimeSec":  stats.UptimeSec,
		})
	}

	return map[string]interface{}{
		"processes": processList,
		"timestamp": time.Now().UnixMilli(),
	}, nil
}

// getSlowRequests 获取慢请求分析
func getSlowRequests(params map[string]interface{}) (interface{}, error) {
	threshold := 3000 // 默认 3000ms
	limit := 50       // 默认 50 条

	if v, ok := params["threshold"]; ok {
		if f, ok := v.(float64); ok {
			threshold = int(f)
		}
	}
	if v, ok := params["limit"]; ok {
		if f, ok := v.(float64); ok {
			limit = int(f)
		}
	}

	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return map[string]interface{}{
			"requests":  []interface{}{},
			"total":     0,
			"threshold": threshold,
		}, nil
	}

	rows, err := todayDB.Query(`
		SELECT call_id, url, method, start_time, end_time, duration, status_code, error_message
		FROM network_records
		WHERE duration >= ?
		ORDER BY duration DESC
		LIMIT ?
	`, threshold, limit)
	if err != nil {
		return nil, fmt.Errorf("query slow requests failed: %w", err)
	}
	defer rows.Close()

	requests := make([]map[string]interface{}, 0)
	for rows.Next() {
		var callID, url, method string
		var startTime, endTime, duration int64
		var statusCode sql.NullInt64
		var errorMsg sql.NullString

		if err := rows.Scan(&callID, &url, &method, &startTime, &endTime, &duration, &statusCode, &errorMsg); err != nil {
			continue
		}

		req := map[string]interface{}{
			"callId":    callID,
			"url":       url,
			"method":    method,
			"startTime": startTime,
			"endTime":   endTime,
			"duration":  duration,
		}
		if statusCode.Valid {
			req["statusCode"] = statusCode.Int64
		}
		if errorMsg.Valid {
			req["error"] = errorMsg.String
		}
		requests = append(requests, req)
	}

	// 统计总数
	var total int
	todayDB.QueryRow(`SELECT COUNT(*) FROM network_records WHERE duration >= ?`, threshold).Scan(&total)

	return map[string]interface{}{
		"requests":  requests,
		"total":     total,
		"threshold": threshold,
		"timestamp": time.Now().UnixMilli(),
	}, nil
}

// getAlerts 获取告警列表
func getAlerts(params map[string]interface{}) (interface{}, error) {
	status := "active" // 默认只看活跃告警
	if v, ok := params["status"]; ok {
		if s, ok := v.(string); ok {
			status = s
		}
	}

	mainDB := storage.GetMainDB()
	if mainDB == nil {
		return map[string]interface{}{
			"alerts": []interface{}{},
			"total":  0,
		}, nil
	}

	var query string
	var args []interface{}

	switch status {
	case "active":
		query = `SELECT id, timestamp, level, type, message, value, threshold, resolved
				 FROM alerts WHERE resolved = 0 ORDER BY timestamp DESC LIMIT 100`
	case "resolved":
		query = `SELECT id, timestamp, level, type, message, value, threshold, resolved
				 FROM alerts WHERE resolved = 1 ORDER BY timestamp DESC LIMIT 100`
	default: // "all"
		query = `SELECT id, timestamp, level, type, message, value, threshold, resolved
				 FROM alerts ORDER BY timestamp DESC LIMIT 100`
	}

	rows, err := mainDB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query alerts failed: %w", err)
	}
	defer rows.Close()

	alerts := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var ts int64
		var level, alertType, message string
		var value, threshold float64
		var resolved int

		if err := rows.Scan(&id, &ts, &level, &alertType, &message, &value, &threshold, &resolved); err != nil {
			continue
		}

		alerts = append(alerts, map[string]interface{}{
			"id":        id,
			"timestamp": ts,
			"level":     level,
			"type":      alertType,
			"message":   message,
			"value":     value,
			"threshold": threshold,
			"resolved":  resolved == 1,
		})
	}

	return map[string]interface{}{
		"alerts":    alerts,
		"total":     len(alerts),
		"status":    status,
		"timestamp": time.Now().UnixMilli(),
	}, nil
}

// generateReport 生成 Markdown 诊断报告
func generateReport(params map[string]interface{}) (interface{}, error) {
	dateStr := time.Now().Format("2006-01-02")
	if v, ok := params["date"]; ok {
		if s, ok := v.(string); ok && s != "" {
			dateStr = s
		}
	}

	// 获取实时指标
	metricsData, _ := getMetrics()
	metrics, _ := metricsData.(map[string]interface{})
	if metrics == nil {
		metrics = map[string]interface{}{
			"cpu":     map[string]interface{}{"total": 0.0, "cores": 0},
			"memory":  map[string]interface{}{"percent": 0.0},
			"disk":    []map[string]interface{}{},
			"network": map[string]interface{}{"gatewayLatency": 0, "dnsLatency": 0, "internetLatency": 0},
		}
	}

	// 获取进程列表
	processData, _ := getProcessList()
	processes, _ := processData.(map[string]interface{})
	if processes == nil {
		processes = map[string]interface{}{"processes": []map[string]interface{}{}}
	}

	// 获取慢请求
	slowData, _ := getSlowRequests(map[string]interface{}{
		"threshold": float64(3000),
		"limit":     float64(5),
	})
	slowReqs, _ := slowData.(map[string]interface{})
	if slowReqs == nil {
		slowReqs = map[string]interface{}{"requests": []map[string]interface{}{}}
	}

	// 获取告警
	alertData, _ := getAlerts(map[string]interface{}{"status": "active"})
	alertsInfo, _ := alertData.(map[string]interface{})
	if alertsInfo == nil {
		alertsInfo = map[string]interface{}{"alerts": []map[string]interface{}{}}
	}

	// 获取 Trace 统计
	var totalTraces, completedTraces, errorTraces int
	var avgDuration int64
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.QueryRow(`SELECT COUNT(*) FROM traces`).Scan(&totalTraces)
		todayDB.QueryRow(`SELECT COUNT(*) FROM traces WHERE status = 'completed'`).Scan(&completedTraces)
		todayDB.QueryRow(`SELECT COUNT(*) FROM traces WHERE status = 'error'`).Scan(&errorTraces)
		todayDB.QueryRow(`SELECT COALESCE(AVG(duration), 0) FROM traces WHERE duration > 0`).Scan(&avgDuration)
	}

	// 构建 Markdown 报告
	var sb strings.Builder

	sb.WriteString("# 边缘监控平台 - 智能诊断报告\n\n")
	sb.WriteString(fmt.Sprintf("**生成时间**: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**报告日期**: %s\n\n", dateStr))
	sb.WriteString("---\n\n")

	// 核心指标
	sb.WriteString("## 核心指标\n\n")
	sb.WriteString("| 指标 | 数值 |\n")
	sb.WriteString("|------|------|\n")

	cpuInfo := metrics["cpu"].(map[string]interface{})
	memInfo := metrics["memory"].(map[string]interface{})

	sb.WriteString(fmt.Sprintf("| CPU 使用率 | %.1f%% |\n", cpuInfo["total"]))
	sb.WriteString(fmt.Sprintf("| CPU 核心数 | %v |\n", cpuInfo["cores"]))
	sb.WriteString(fmt.Sprintf("| 内存使用率 | %.1f%% |\n", memInfo["percent"]))
	sb.WriteString(fmt.Sprintf("| 总请求数 | %d |\n", totalTraces))
	sb.WriteString(fmt.Sprintf("| 完成请求 | %d |\n", completedTraces))
	sb.WriteString(fmt.Sprintf("| 错误请求 | %d |\n", errorTraces))

	if totalTraces > 0 {
		successRate := float64(completedTraces) / float64(totalTraces) * 100
		sb.WriteString(fmt.Sprintf("| 成功率 | %.2f%% |\n", successRate))
	}
	sb.WriteString(fmt.Sprintf("| 平均耗时 | %dms |\n", avgDuration))
	sb.WriteString("\n")

	// 磁盘信息
	sb.WriteString("## 磁盘状态\n\n")
	sb.WriteString("| 挂载点 | 总容量(GB) | 可用(GB) | 可用比例 |\n")
	sb.WriteString("|--------|-----------|---------|----------|\n")
	diskInfos := metrics["disk"].([]map[string]interface{})
	for _, d := range diskInfos {
		sb.WriteString(fmt.Sprintf("| %s | %.1f | %.1f | %.1f%% |\n",
			d["mount"], d["totalGB"], d["freeGB"], d["freePercent"]))
	}
	sb.WriteString("\n")

	// 网络状态
	networkInfo := metrics["network"].(map[string]interface{})
	sb.WriteString("## 网络状态\n\n")
	sb.WriteString("| 指标 | 延迟(ms) |\n")
	sb.WriteString("|------|----------|\n")
	sb.WriteString(fmt.Sprintf("| 网关 | %v |\n", networkInfo["gatewayLatency"]))
	sb.WriteString(fmt.Sprintf("| DNS | %v |\n", networkInfo["dnsLatency"]))
	sb.WriteString(fmt.Sprintf("| 互联网 | %v |\n", networkInfo["internetLatency"]))
	sb.WriteString("\n")

	// 进程状态
	sb.WriteString("## 进程状态\n\n")
	sb.WriteString("| 进程名 | 状态 | CPU% | 内存(MB) | 线程数 |\n")
	sb.WriteString("|--------|------|------|---------|--------|\n")
	processList := processes["processes"].([]map[string]interface{})
	for _, p := range processList {
		status := "Running"
		if !p["exists"].(bool) {
			status = "Stopped"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %.1f | %.1f | %v |\n",
			p["name"], status, p["cpuPercent"], p["memoryMB"], p["threads"]))
	}
	sb.WriteString("\n")

	// 慢请求 TOP5
	sb.WriteString("## 慢请求 TOP5\n\n")
	reqs := slowReqs["requests"].([]map[string]interface{})
	if len(reqs) > 0 {
		sb.WriteString("| CallID | URL | 方法 | 耗时(ms) |\n")
		sb.WriteString("|--------|-----|------|----------|\n")
		for _, r := range reqs {
			sb.WriteString(fmt.Sprintf("| %s | %s | %s | %v |\n",
				r["callId"], r["url"], r["method"], r["duration"]))
		}
	} else {
		sb.WriteString("暂无慢请求记录。\n")
	}
	sb.WriteString("\n")

	// 活跃告警
	sb.WriteString("## 活跃告警\n\n")
	alertsList := alertsInfo["alerts"].([]map[string]interface{})
	if len(alertsList) > 0 {
		for _, a := range alertsList {
			icon := "INFO"
			switch a["level"].(string) {
			case "critical":
				icon = "CRITICAL"
			case "error":
				icon = "ERROR"
			case "warning":
				icon = "WARNING"
			}
			sb.WriteString(fmt.Sprintf("- **%s**: %s\n", icon, a["message"]))
		}
	} else {
		sb.WriteString("暂无活跃告警。\n")
	}
	sb.WriteString("\n")

	// Mermaid 趋势图（占位数据）
	sb.WriteString("## 趋势图\n\n")
	sb.WriteString("```mermaid\n")
	sb.WriteString("xychart-beta\n")
	sb.WriteString("    title \"24 小时请求量趋势\"\n")
	sb.WriteString("    x-axis [00, 04, 08, 12, 16, 20, 24]\n")

	// 查询每小时 Trace 数
	hourCounts := make([]int, 7)
	if todayDB != nil {
		hours := []int{0, 4, 8, 12, 16, 20, 24}
		for i := 0; i < len(hours)-1; i++ {
			startHour := time.Now().Truncate(24 * time.Hour).Add(time.Duration(hours[i]) * time.Hour).UnixMilli()
			endHour := time.Now().Truncate(24 * time.Hour).Add(time.Duration(hours[i+1]) * time.Hour).UnixMilli()
			todayDB.QueryRow(`SELECT COUNT(*) FROM traces WHERE start_time >= ? AND start_time < ?`,
				startHour, endHour).Scan(&hourCounts[i])
		}
	}

	maxCount := 100
	for _, c := range hourCounts {
		if c > maxCount {
			maxCount = c
		}
	}
	sb.WriteString(fmt.Sprintf("    y-axis \"请求数\" 0 --> %d\n", maxCount))
	sb.WriteString(fmt.Sprintf("    line [%d, %d, %d, %d, %d, %d, %d]\n",
		hourCounts[0], hourCounts[1], hourCounts[2], hourCounts[3], hourCounts[4], hourCounts[5], hourCounts[6]))
	sb.WriteString("```\n\n")

	sb.WriteString("---\n\n")
	sb.WriteString(fmt.Sprintf("*报告由 Chimera Monitor 自动生成 - %s*\n", time.Now().Format("2006-01-02 15:04:05")))

	markdown := sb.String()

	return map[string]interface{}{
		"markdown":  markdown,
		"date":      dateStr,
		"timestamp": time.Now().UnixMilli(),
	}, nil
}

// queryTraces 查询链路追踪
func queryTraces(params map[string]interface{}) (interface{}, error) {
	limit := 20
	if v, ok := params["limit"]; ok {
		if f, ok := v.(float64); ok {
			limit = int(f)
		}
	}

	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return map[string]interface{}{
			"traces": []interface{}{},
			"total":  0,
		}, nil
	}

	// 构建查询
	var query string
	var args []interface{}

	if callID, ok := params["callId"]; ok && callID != "" {
		// 按 callId 精确查询
		query = `SELECT trace_id, trace_type, start_time, end_time, status, duration, metadata
				 FROM traces WHERE trace_id = ? LIMIT 1`
		args = append(args, callID)
	} else if traceType, ok := params["traceType"]; ok && traceType != "" {
		// 按类型查询
		query = `SELECT trace_id, trace_type, start_time, end_time, status, duration, metadata
				 FROM traces WHERE trace_type = ? ORDER BY start_time DESC LIMIT ?`
		args = append(args, traceType, limit)
	} else {
		// 查询全部
		query = `SELECT trace_id, trace_type, start_time, end_time, status, duration, metadata
				 FROM traces ORDER BY start_time DESC LIMIT ?`
		args = append(args, limit)
	}

	rows, err := todayDB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query traces failed: %w", err)
	}
	defer rows.Close()

	traces := make([]map[string]interface{}, 0)
	for rows.Next() {
		var traceID, traceType, status string
		var startTime int64
		var endTime sql.NullInt64
		var duration sql.NullInt64
		var metadata sql.NullString

		if err := rows.Scan(&traceID, &traceType, &startTime, &endTime, &status, &duration, &metadata); err != nil {
			continue
		}

		trace := map[string]interface{}{
			"traceId":   traceID,
			"traceType": traceType,
			"startTime": startTime,
			"status":    status,
		}
		if endTime.Valid {
			trace["endTime"] = endTime.Int64
		}
		if duration.Valid {
			trace["duration"] = duration.Int64
		}
		if metadata.Valid {
			trace["metadata"] = metadata.String
		}

		// 查询该 Trace 下的 Spans
		spanRows, err := todayDB.Query(`
			SELECT span_id, span_name, parent_span_id, start_time, end_time, status, duration
			FROM spans WHERE trace_id = ? ORDER BY start_time
		`, traceID)
		if err == nil {
			spans := make([]map[string]interface{}, 0)
			for spanRows.Next() {
				var spanID, spanName, spanStatus string
				var parentSpanID sql.NullString
				var spanStart int64
				var spanEnd, spanDuration sql.NullInt64

				if err := spanRows.Scan(&spanID, &spanName, &parentSpanID, &spanStart, &spanEnd, &spanStatus, &spanDuration); err != nil {
					continue
				}

				span := map[string]interface{}{
					"spanId":    spanID,
					"spanName":  spanName,
					"startTime": spanStart,
					"status":    spanStatus,
				}
				if parentSpanID.Valid {
					span["parentSpanId"] = parentSpanID.String
				}
				if spanEnd.Valid {
					span["endTime"] = spanEnd.Int64
				}
				if spanDuration.Valid {
					span["duration"] = spanDuration.Int64
				}
				spans = append(spans, span)
			}
			spanRows.Close()
			trace["spans"] = spans
		}

		traces = append(traces, trace)
	}

	return map[string]interface{}{
		"traces":    traces,
		"total":     len(traces),
		"timestamp": time.Now().UnixMilli(),
	}, nil
}
