package core

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"chimera-monitor-backend/native/windows"
	"chimera-monitor-backend/storage"
)

// MonitorConfig 监控配置
type MonitorConfig struct {
	StoreID        string `json:"storeId"`
	POSCode        string `json:"posCode"`
	POSAddress     string `json:"posAddress"`
	IsHost         bool   `json:"isHost"`
	DataDir        string `json:"dataDir"`
	HTTPPort       int    `json:"port"`
	StandaloneMode bool   `json:"standaloneMode"`
}

var (
	config      MonitorConfig
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	wsManager   *WebSocketManager
)

// Initialize 初始化核心服务
func Initialize(cfg MonitorConfig) error {
	config = cfg
	ctx, cancel = context.WithCancel(context.Background())
	
	// 设置全局配置到 storage 包
	storage.SetConfig(cfg.StoreID, cfg.POSCode)
	
	// 初始化 WebSocket 管理器
	wsManager = NewWebSocketManager()
	
	return nil
}

// GetWSManager 获取 WebSocket 管理器（供 HTTP 服务器使用）
func GetWSManager() *WebSocketManager {
	return wsManager
}

// HandleStartTrace 开始 Trace
func HandleStartTrace(traceID, traceType string, metadata map[string]interface{}) string {
	ts := time.Now().UnixMilli()
	
	// 1. 写入 JSON Lines（通过缓冲区）
	logData := map[string]interface{}{
		"type":      "trace_start",
		"timestamp": ts,
		"traceId":   traceID,
		"traceType": traceType,
		"metadata":  metadata,
	}
	storage.LogWriter.Write("trace_start", logData)
	
	// 2. 写入 SQLite traces 表
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		metadataJSON, _ := json.Marshal(metadata)
		todayDB.Exec(`
			INSERT INTO traces (trace_id, trace_type, start_time, status, metadata)
			VALUES (?, ?, ?, 'running', ?)
		`, traceID, traceType, ts, string(metadataJSON))
	}
	
	return traceID
}

// HandleStartSpan 开始 Span
func HandleStartSpan(traceID, spanID, spanName, parentSpanID string) string {
	ts := time.Now().UnixMilli()
	
	// 1. 写入 JSON Lines
	logData := map[string]interface{}{
		"type":         "span_start",
		"timestamp":    ts,
		"traceId":      traceID,
		"spanId":       spanID,
		"spanName":     spanName,
		"parentSpanId": parentSpanID,
	}
	storage.LogWriter.Write("span_start", logData)
	
	// 2. 写入 SQLite spans 表
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.Exec(`
			INSERT INTO spans (span_id, trace_id, span_name, parent_span_id, start_time, status)
			VALUES (?, ?, ?, ?, ?, 'running')
		`, spanID, traceID, spanName, parentSpanID, ts)
	}
	
	return spanID
}

// HandleEndSpan 结束 Span
func HandleEndSpan(traceID, spanID string) {
	ts := time.Now().UnixMilli()
	
	// 1. 写入 JSON Lines
	logData := map[string]interface{}{
		"type":      "span_end",
		"timestamp": ts,
		"traceId":   traceID,
		"spanId":    spanID,
	}
	storage.LogWriter.Write("span_end", logData)
	
	// 2. 更新 SQLite spans 表
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.Exec(`
			UPDATE spans 
			SET end_time = ?, status = 'completed', duration = ? - start_time
			WHERE span_id = ? AND trace_id = ?
		`, ts, ts, spanID, traceID)
	}
}

// HandleEndTrace 结束 Trace
func HandleEndTrace(traceID string) {
	ts := time.Now().UnixMilli()
	
	// 1. 写入 JSON Lines
	logData := map[string]interface{}{
		"type":      "trace_end",
		"timestamp": ts,
		"traceId":   traceID,
	}
	storage.LogWriter.Write("trace_end", logData)
	
	// 2. 更新 SQLite traces 表
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.Exec(`
			UPDATE traces 
			SET end_time = ?, status = 'completed', duration = ? - start_time
			WHERE trace_id = ?
		`, ts, ts, traceID)
	}
}

// HandleTrackNetwork 记录网络请求
func HandleTrackNetwork(callID, url, method string, startTime, endTime int64, statusCode *int, errorMessage *string) {
	duration := endTime - startTime
	
	// 1. 写入 JSON Lines
	logData := map[string]interface{}{
		"type":       "network",
		"timestamp":  endTime,
		"callId":     callID,
		"url":        url,
		"method":     method,
		"startTime":  startTime,
		"endTime":    endTime,
		"duration":   duration,
		"statusCode": statusCode,
		"error":      errorMessage,
	}
	storage.LogWriter.Write("network", logData)
	
	// 2. 写入 SQLite network_records 表
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.Exec(`
			INSERT INTO network_records (call_id, url, method, start_time, end_time, duration, status_code, error_message)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, callID, url, method, startTime, endTime, duration, statusCode, errorMessage)
	}
}

// StartScheduler 启动定时任务调度器
func StartScheduler() {
	fmt.Println("[Scheduler] Started")
	
	// 获取默认网关（用于网络监控）
	gatewayIP := getGatewayIP()
	if gatewayIP == "" {
		gatewayIP = "192.168.1.1" // 备用网关
	}
	fmt.Printf("[Scheduler] Using gateway: %s\n", gatewayIP)
	
	// 启动告警检测器
	go StartAlertChecker()
	
	// 每秒采集系统指标和网络指标
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	// 每 5 秒采集进程指标
	processTicker := time.NewTicker(5 * time.Second)
	defer processTicker.Stop()
	
	// 每分钟聚合统计
	minuteTicker := time.NewTicker(1 * time.Minute)
	defer minuteTicker.Stop()
	
	// 磁盘监控：启动时采集一次，然后每小时采集
	collectDiskMetrics()
	diskTicker := time.NewTicker(1 * time.Hour)
	defer diskTicker.Stop()
	
	for {
		select {
		case <-ticker.C:
			collectSystemMetrics(gatewayIP)
			
		case <-processTicker.C:
			collectProcessMetrics()
			
		case <-minuteTicker.C:
			aggregateMinuteMetrics()
			
		case <-diskTicker.C:
			collectDiskMetrics()
		}
	}
}

func collectMetrics() {
	ts := time.Now().UnixMilli()
	
	// TODO: 获取 CPU/内存使用率（需要 native 调用）
	cpuTotal := 0.0  // 占位符
	memoryPercent := 0.0  // 占位符
	
	// TODO: 获取网络延迟（网关、DNS、外网）
	gatewayLatency := 0  // 占位符
	dnsLatency := 0  // 占位符
	internetLatency := 0  // 占位符
	
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}
	
	// 写入 metrics_live 表（实时指标，5 分钟保留）
	todayDB.Exec(`
		INSERT OR REPLACE INTO metrics_live (timestamp, cpu_total, memory_percent)
		VALUES (?, ?, ?)
	`, ts, cpuTotal, memoryPercent)
	
	// 写入 network_live 表（实时网络，5 分钟保留）
	todayDB.Exec(`
		INSERT OR REPLACE INTO network_live (timestamp, gateway_latency, dns_latency, internet_latency)
		VALUES (?, ?, ?, ?)
	`, ts, gatewayLatency, dnsLatency, internetLatency)
	
	// TODO: WebSocket 推送实时数据
	// wsManager.BroadcastMetrics(cpuTotal, memoryPercent, gatewayLatency, dnsLatency, internetLatency)
}

// getGatewayIP 获取默认网关 IP
func getGatewayIP() string {
	gateway := windows.GetDefaultGateway()
	if gateway != "" {
		return gateway
	}
	return "192.168.1.1" // 备用网关
}

// collectSystemMetrics 采集系统和网络指标（每秒）
func collectSystemMetrics(gatewayIP string) {
	ts := time.Now().UnixMilli()
	
	// 获取 CPU 使用率
	cpuTotal := windows.GetCPUTotalPercent()
	
	// 获取内存使用率
	_, _, _, memoryPercent := windows.GetMemoryInfo()
	
	// Ping 网关
	gatewayLatency := windows.Ping(gatewayIP, 1000)
	
	// Ping DNS
	dnsLatency := windows.Ping("223.5.5.5", 2000)
	
	// Ping 互联网
	internetLatency := windows.Ping("qq.com", 3000)
	
	// 写入 JSON Lines
	logWriter := storage.LogWriter
	logWriter.Write("cpu", map[string]interface{}{
		"timestamp": ts,
		"cpu_total": cpuTotal,
	})
	logWriter.Write("memory", map[string]interface{}{
		"timestamp":    ts,
		"memory_percent": memoryPercent,
	})
	logWriter.Write("ping_gateway", map[string]interface{}{
		"timestamp": ts,
		"latency":   gatewayLatency,
		"target":    gatewayIP,
	})
	logWriter.Write("ping_dns", map[string]interface{}{
		"timestamp": ts,
		"latency":   dnsLatency,
		"target":    "223.5.5.5",
	})
	logWriter.Write("ping_internet", map[string]interface{}{
		"timestamp": ts,
		"latency":   internetLatency,
		"target":    "qq.com",
	})
	
	// 写入 SQLite 实时表
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}
	
	now := time.Now().UnixMilli()
	
	todayDB.Exec(`
		INSERT OR REPLACE INTO metrics_live (timestamp, cpu_total, memory_percent, created_at)
		VALUES (?, ?, ?, ?)
	`, ts, cpuTotal, memoryPercent, now)
	
	todayDB.Exec(`
		INSERT OR REPLACE INTO network_live (timestamp, gateway_latency, dns_latency, internet_latency, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, ts, gatewayLatency, dnsLatency, internetLatency, now)
	
	// WebSocket 推送实时数据
	wsManager.BroadcastMetrics(cpuTotal, memoryPercent, gatewayLatency, dnsLatency, internetLatency)
	
	// 清理过期数据（>5 分钟）
	cutoffTs := time.Now().Add(-5 * time.Minute).UnixMilli()
	todayDB.Exec(`DELETE FROM metrics_live WHERE timestamp < ?`, cutoffTs)
	todayDB.Exec(`DELETE FROM network_live WHERE timestamp < ?`, cutoffTs)
}

// collectProcessMetrics 采集进程指标（每 5 秒）
func collectProcessMetrics() {
	ts := time.Now().UnixMilli()
	
	// 监控 CXJPos.exe 进程
	stats := windows.GetProcessStats("CXJPos.exe")
	
	// 写入 JSON Lines
	storage.LogWriter.Write("process", map[string]interface{}{
		"timestamp":   ts,
		"process_name": "CXJPos.exe",
		"exists":      stats.Exists,
		"cpu_percent": stats.CPUPercent,
		"memory_mb":   stats.MemoryMB,
		"threads":     stats.Threads,
		"uptime_sec":  stats.UptimeSec,
	})
	
	// 写入 SQLite process_live 表
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}
	
	now := time.Now().UnixMilli()
	
	todayDB.Exec(`
		INSERT OR REPLACE INTO process_live (timestamp, process_name, cpu_percent, memory_mb, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, ts, "CXJPos.exe", stats.CPUPercent, stats.MemoryMB, now)
	
	// WebSocket 推送进程数据
	wsManager.BroadcastProcess("CXJPos.exe", stats.CPUPercent, stats.MemoryMB)
	
	// 清理过期数据
	cutoffTs := time.Now().Add(-5 * time.Minute).UnixMilli()
	todayDB.Exec(`DELETE FROM process_live WHERE timestamp < ?`, cutoffTs)
}

// collectDiskMetrics 采集磁盘指标（启动时 + 每小时）
func collectDiskMetrics() {
	ts := time.Now().UnixMilli()
	disks := windows.GetAllDisks()
	
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}
	
	for _, disk := range disks {
		// 写入 JSON Lines
		storage.LogWriter.Write("disk", map[string]interface{}{
			"timestamp":    ts,
			"mount":        disk.Mount,
			"total_gb":     disk.TotalGB,
			"free_gb":      disk.FreeGB,
			"free_percent": disk.FreePercent,
		})
		
		// 检查告警
		level, message, shouldAlert := windows.CheckDiskAlert(disk.FreePercent)
		var warning *string
		if level == "warning" || level == "error" || level == "critical" {
			warning = &level
		}
		
		// 写入 SQLite disk_snapshot 表
		now := time.Now().UnixMilli()
		todayDB.Exec(`
			INSERT INTO disk_snapshot (timestamp, mount, total_gb, free_gb, free_percent, warning, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, ts, disk.Mount, disk.TotalGB, disk.FreeGB, disk.FreePercent, warning, now)
		
		// 如果触发告警，写入 alerts 表
		if shouldAlert {
			createAlert(level, "disk", message, disk.FreePercent, float64(int(disk.FreePercent)))
		}
	}
}

// aggregateMinuteMetrics 每分钟聚合统计
func aggregateMinuteMetrics() {
	ts := time.Now().UnixMilli()
	
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}
	
	// 计算过去 1 分钟的平均值
	var avgCPU, avgMem float64
	var gwLatency, dnsLatency, inetLatency int
	var gwSuccessRate, gwJitter float64
	
	todayDB.QueryRow(`
		SELECT AVG(cpu_total), AVG(memory_percent)
		FROM metrics_live
		WHERE timestamp >= ? AND timestamp < ?
	`, ts-60000, ts).Scan(&avgCPU, &avgMem)
	
	// 计算网络统计
	todayDB.QueryRow(`
		SELECT 
			AVG(CASE WHEN gateway_latency > 0 THEN gateway_latency END),
			AVG(CASE WHEN dns_latency > 0 THEN dns_latency END),
			AVG(CASE WHEN internet_latency > 0 THEN internet_latency END),
			CAST(SUM(CASE WHEN gateway_latency < 0 THEN 1 ELSE 0 END) AS REAL) / COUNT(*)
		FROM network_live
		WHERE timestamp >= ? AND timestamp < ?
	`, ts-60000, ts).Scan(&gwLatency, &dnsLatency, &inetLatency, &gwSuccessRate)
	
	// 简化抖动计算（实际应该用标准差）
	gwJitter = 0.0
	
	// 写入 metrics_realtime 表
	todayDB.Exec(`
		INSERT INTO metrics_realtime 
		(timestamp, cpu_total, memory_percent, gateway_latency, gateway_success_rate, gateway_jitter, dns_latency, internet_latency)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, ts, avgCPU, avgMem, gwLatency, gwSuccessRate, gwJitter, dnsLatency, inetLatency)
}

// createAlert 创建告警记录
func createAlert(level, alertType, message string, value float64, threshold float64) {
	ts := time.Now().UnixMilli()
	
	mainDB := storage.GetMainDB()
	if mainDB == nil {
		return
	}
	
	// 检查是否已有相同活跃告警
	var exists bool
	mainDB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM alerts WHERE level=? AND type=? AND message=? AND resolved=FALSE)
	`, level, alertType, message).Scan(&exists)
	
	if !exists {
		mainDB.Exec(`
			INSERT INTO alerts (timestamp, level, type, message, value, threshold, resolved, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, ?)
		`, ts, level, alertType, message, value, threshold, ts)
		
		// WebSocket 推送新告警
		wsManager.BroadcastAlert(Alert{
			Level:     level,
			Type:      alertType,
			Message:   message,
			Timestamp: ts,
		})
	}
}

// Alert 告警结构
type Alert struct {
	ID        int64  `json:"id"`
	Level     string `json:"level"`
	Type      string `json:"type"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// Shutdown 关闭服务
func Shutdown() {
	fmt.Println("[Core] Shutting down...")
	cancel()
	wg.Wait()
	storage.LogWriter.Flush()
	fmt.Println("[Core] Shutdown complete")
}
