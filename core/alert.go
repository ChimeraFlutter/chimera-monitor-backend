package core

import (
	"fmt"
	"time"

	"chimera-monitor-backend/native/windows"
	"chimera-monitor-backend/storage"
)

// StartAlertChecker 启动告警检测器（每 10 秒检查一次）
func StartAlertChecker() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		checkDiskAlerts()
		checkNetworkAlerts()
		checkProcessAlerts()
	}
}

// checkDiskAlerts 检查磁盘告警
func checkDiskAlerts() {
	mainDB := storage.GetMainDB()
	if mainDB == nil {
		return
	}

	// 查询最新磁盘快照
	rows, err := mainDB.Query(`
		SELECT mount, free_percent
		FROM disk_snapshot
		ORDER BY timestamp DESC
		LIMIT 10
	`)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var mount string
		var freePercent float64
		rows.Scan(&mount, &freePercent)

		level, message, shouldAlert := windows.CheckDiskAlert(freePercent)
		if shouldAlert {
			createAlert(level, "disk", message, freePercent, float64(int(freePercent)))
		}
	}
}

// checkNetworkAlerts 检查网络告警
func checkNetworkAlerts() {
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}

	// 查询最新网络指标
	var lossRate float64
	var latency int

	todayDB.QueryRow(`
		SELECT gateway_success_rate, gateway_latency
		FROM metrics_realtime
		ORDER BY timestamp DESC
		LIMIT 1
	`).Scan(&lossRate, &latency)

	// 丢包率告警
	if lossRate > 0.1 {
		createAlert("error", "network", fmt.Sprintf("网络丢包严重 %.0f%%", lossRate*100), lossRate, 0.1)
	}

	// 延迟告警
	if latency > 500 {
		createAlert("warning", "network", fmt.Sprintf("网络延迟过高 %dms", latency), float64(latency), 500)
	}
}

// checkProcessAlerts 检查进程告警
func checkProcessAlerts() {
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}

	var running bool
	var cpuPercent float64
	var memoryMB float64

	todayDB.QueryRow(`
		SELECT 
			CASE WHEN cpu_percent > 0 THEN TRUE ELSE FALSE END as running,
			cpu_percent,
			memory_mb
		FROM process_live
		WHERE process_name = 'CXJPos.exe'
		ORDER BY timestamp DESC
		LIMIT 1
	`).Scan(&running, &cpuPercent, &memoryMB)

	// 进程不存在告警
	if !running {
		createAlert("critical", "process", "CXJPos.exe 进程崩溃", 0, 1)
	} else {
		// CPU 占用告警
		if cpuPercent > 50 {
			createAlert("warning", "process", fmt.Sprintf("进程 CPU 占用过高 %.0f%%", cpuPercent), cpuPercent, 50)
		}

		// 内存占用告警
		if memoryMB > 1024 {
			createAlert("warning", "process", fmt.Sprintf("进程内存占用过高 %.0fMB", memoryMB), memoryMB, 1024)
		}
	}
}

// checkMemoryAlert 检查内存告警（可选，集成在系统采集中）
func checkMemoryAlert(memoryPercent float64) {
	if memoryPercent > 90 {
		createAlert("warning", "memory", fmt.Sprintf("内存使用率过高 %.0f%%", memoryPercent), memoryPercent, 90)
	}
}

// checkCPUAlert 检查 CPU 持续高占用（需要历史数据）
func checkCPUAlert() {
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		return
	}

	// 检查过去 5 分钟的 CPU 平均值
	var avgCPU float64
	cutoffTs := time.Now().Add(-5 * time.Minute).UnixMilli()

	todayDB.QueryRow(`
		SELECT AVG(cpu_total)
		FROM metrics_live
		WHERE timestamp >= ?
	`, cutoffTs).Scan(&avgCPU)

	if avgCPU > 95 {
		createAlert("warning", "cpu", fmt.Sprintf("CPU 使用率持续过高 %.0f%%", avgCPU), avgCPU, 95)
	}
}
