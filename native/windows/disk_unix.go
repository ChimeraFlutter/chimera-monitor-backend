//go:build !windows
// +build !windows

package windows

// DiskInfo 磁盘信息（跨平台）
type DiskInfo struct {
	Mount       string  // 挂载点
	TotalGB     float64 // 总空间（GB）
	FreeGB      float64 // 可用空间（GB）
	FreePercent float64 // 可用百分比
}
