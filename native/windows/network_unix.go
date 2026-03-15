//go:build !windows
// +build !windows

package windows

// ProcessStats 进程统计信息（跨平台）
type ProcessStats struct {
	Exists      bool
	CPUPercent  float64
	MemoryMB    float64
	Threads     int
	UptimeSec   int
}

// HopResult Traceroute 跳结果（跨平台）
type HopResult struct {
	Hop     int
	IP      string
	Latency int // -1 表示超时
}

// Traceroute 执行路由追踪（macOS/Linux 占位符）
func Traceroute(targetIP string, maxHops int) ([]HopResult, error) {
	// TODO: 实现 macOS/Linux 的 Traceroute
	return []HopResult{
		{Hop: 1, IP: "192.168.1.1", Latency: 1},
		{Hop: 2, IP: "10.0.0.1", Latency: 5},
		{Hop: 3, IP: "*", Latency: -1},
	}, nil
}

// NetworkDiagnosis 网络诊断结果（跨平台）
type NetworkDiagnosis struct {
	Gateway        string
	GatewayStatus  string
	GatewayLatency int
	DNSStatus      string
	DNSLatency     int
	InternetStatus string
	InternetLatency int
	TracerouteHops []HopResult
	FailHop        int
	ProblemType    string
}

// DiagnoseNetwork 完整网络诊断（macOS/Linux 占位符）
func DiagnoseNetwork(gatewayIP string) *NetworkDiagnosis {
	return &NetworkDiagnosis{
		Gateway:        gatewayIP,
		GatewayStatus:  "ok",
		GatewayLatency: 1,
		DNSStatus:      "ok",
		DNSLatency:     15,
		InternetStatus: "ok",
		InternetLatency: 20,
	}
}
