//go:build !windows
// +build !windows

package windows

import (
	"fmt"
	"math/rand"
	"time"
)

// GetCPUTotalPercent 获取 CPU 总使用率（macOS/Linux 占位符）
func GetCPUTotalPercent() float64 {
	// TODO: 实现 macOS/Linux 的 CPU 采集
	// 暂时返回随机值用于测试
	return float64(rand.Intn(30)) + 10.0
}

// GetCPUCoreCount 获取 CPU 核心数
func GetCPUCoreCount() int {
	// TODO: 实现 macOS/Linux 的核心数获取
	return 8
}

// GetMemoryInfo 获取内存信息（macOS/Linux 占位符）
func GetMemoryInfo() (total, used, free uint64, percent float64) {
	// TODO: 实现 macOS/Linux 的内存采集
	total = 16 * 1024 * 1024 * 1024 // 16GB
	percent = float64(rand.Intn(40)) + 20.0
	used = uint64(float64(total) * percent / 100.0)
	free = total - used
	return
}

// GetDiskCount 获取磁盘数量（macOS/Linux 占位符）
func GetDiskCount() int {
	return 1
}

// GetDefaultGateway 获取默认网关 IP（macOS/Linux 占位符）
func GetDefaultGateway() string {
	return "192.168.1.1"
}

// Ping 执行 Ping 操作（macOS/Linux 占位符）
func Ping(ip string, timeoutMs int) int {
	// TODO: 实现 macOS/Linux 的 Ping
	// 模拟延迟
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(20) + 5
}

// GetAllDisks 获取所有磁盘信息（macOS/Linux 占位符）
func GetAllDisks() []DiskInfo {
	return []DiskInfo{
		{
			Mount:       "/",
			TotalGB:     500.0,
			FreeGB:      200.0,
			FreePercent: 40.0,
		},
	}
}

// GetProcessStats 获取进程统计信息（macOS/Linux 占位符）
func GetProcessStats(name string) ProcessStats {
	// TODO: 实现 macOS/Linux 的进程监控
	return ProcessStats{
		Exists:     true,
		CPUPercent: float64(rand.Intn(20)),
		MemoryMB:   float64(rand.Intn(200)) + 100,
		Threads:    10,
		UptimeSec:  int(time.Since(time.Now().Add(-1*time.Hour)).Seconds()),
	}
}

// CheckDiskAlert 检查磁盘告警
func CheckDiskAlert(freePercent float64) (level string, message string, shouldAlert bool) {
	if freePercent < 5 {
		return "critical", fmt.Sprintf("磁盘空间危急 %.0f%%", freePercent), true
	} else if freePercent < 10 {
		return "error", fmt.Sprintf("磁盘空间严重不足 %.0f%%", freePercent), true
	} else if freePercent < 25 {
		return "warning", fmt.Sprintf("磁盘空间不足 %.0f%%", freePercent), true
	}
	return "", "", false
}
