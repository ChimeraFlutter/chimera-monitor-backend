//go:build windows
// +build windows

package windows

/*
#include <windows.h>
#include <psapi.h>
#include <tlhelp32.h>

typedef struct {
    int exists;
    uint64_t kernelTime;
    uint64_t userTime;
    double memoryMB;
    int threads;
    int uptimeSec;
} ProcessStatsRaw;

ProcessStatsRaw GetProcessStatsRaw(const char* name) {
    ProcessStatsRaw result = {0, 0, 0, 0.0, 0, 0};
    
    HANDLE hSnapshot = CreateToolhelp32Snapshot(TH32CS_SNAPPROCESS, 0);
    if (hSnapshot == INVALID_HANDLE_VALUE) {
        return result;
    }
    
    PROCESSENTRY32 pe;
    pe.dwSize = sizeof(PROCESSENTRY32);
    
    if (!Process32First(hSnapshot, &pe)) {
        CloseHandle(hSnapshot);
        return result;
    }
    
    DWORD targetPid = 0;
    do {
        if (_stricmp(pe.szExeFile, name) == 0) {
            targetPid = pe.th32ProcessID;
            result.threads = pe.cntThreads;
            break;
        }
    } while (Process32Next(hSnapshot, &pe));
    
    CloseHandle(hSnapshot);
    
    if (targetPid == 0) {
        return result;
    }
    
    result.exists = 1;
    
    HANDLE hProcess = OpenProcess(PROCESS_QUERY_INFORMATION | PROCESS_VM_READ, FALSE, targetPid);
    if (!hProcess) {
        return result;
    }
    
    // 内存信息
    PROCESS_MEMORY_COUNTERS pmc;
    if (GetProcessMemoryInfo(hProcess, &pmc, sizeof(pmc))) {
        result.memoryMB = (double)(pmc.WorkingSetSize / 1024 / 1024);
    }
    
    // 时间信息
    FILETIME creationTime, exitTime, kernelTime, userTime;
    if (GetProcessTimes(hProcess, &creationTime, &exitTime, &kernelTime, &userTime)) {
        result.kernelTime = ((uint64_t)kernelTime.dwHighDateTime << 32) | kernelTime.dwLowDateTime;
        result.userTime = ((uint64_t)userTime.dwHighDateTime << 32) | userTime.dwLowDateTime;
        
        // 运行时长
        FILETIME now;
        GetSystemTimeAsFileTime(&now);
        uint64_t now64 = ((uint64_t)now.dwHighDateTime << 32) | now.dwLowDateTime;
        uint64_t creation64 = ((uint64_t)creationTime.dwHighDateTime << 32) | creationTime.dwLowDateTime;
        result.uptimeSec = (int)((now64 - creation64) / 10000000);
    }
    
    CloseHandle(hProcess);
    return result;
}
*/
import "C"
import (
	"sync"
	"time"
	"unsafe"
)

var (
	processStatsLock sync.Mutex
	lastKernelTime   = make(map[string]uint64)
	lastUserTime     = make(map[string]uint64)
	lastStatsTime    = make(map[string]time.Time)
)

// ProcessStats 进程统计信息
type ProcessStats struct {
	Exists      bool
	CPUPercent  float64
	MemoryMB    float64
	Threads     int
	UptimeSec   int
}

// GetProcessStats 获取进程统计信息（带 CPU 计算）
func GetProcessStats(name string) ProcessStats {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	
	cStats := C.GetProcessStatsRaw(cName)
	
	stats := ProcessStats{
		Exists:    cStats.exists != 0,
		MemoryMB:  float64(cStats.memoryMB),
		Threads:   int(cStats.threads),
		UptimeSec: int(cStats.uptimeSec),
	}
	
	if !stats.Exists {
		// 清理历史记录
		processStatsLock.Lock()
		delete(lastKernelTime, name)
		delete(lastUserTime, name)
		delete(lastStatsTime, name)
		processStatsLock.Unlock()
		return stats
	}
	
	// 计算 CPU 使用率
	processStatsLock.Lock()
	defer processStatsLock.Unlock()
	
	now := time.Now()
	currentKernel := uint64(cStats.kernelTime)
	currentUser := uint64(cStats.userTime)
	
	if lastTime, ok := lastStatsTime[name]; ok {
		delta := now.Sub(lastTime).Seconds()
		if delta > 0 {
			// 计算进程 CPU 时间增量
			kernelDelta := float64(currentKernel - lastKernelTime[name])
			userDelta := float64(currentUser - lastUserTime[name])
			
			// 转换为秒（FILETIME 单位是 100 纳秒）
			processTimeDelta := (kernelDelta + userDelta) / 10000000.0
			
			// CPU 百分比 = 进程时间增量 / 实际时间增量 * 100
			// 注意：这是单核的百分比，多核需要除以核心数
			cpuPercent := (processTimeDelta / delta) * 100.0
			
			// 限制在合理范围
			if cpuPercent < 0 {
				cpuPercent = 0
			}
			if cpuPercent > 100 {
				cpuPercent = 100
			}
			
			stats.CPUPercent = cpuPercent
		}
	}
	
	// 保存状态供下次计算
	lastKernelTime[name] = currentKernel
	lastUserTime[name] = currentUser
	lastStatsTime[name] = now
	
	return stats
}
