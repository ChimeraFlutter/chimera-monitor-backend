//go:build windows
// +build windows

package windows

/*
#include <windows.h>
#include <psapi.h>
#include <tlhelp32.h>
#include <iphlpapi.h>
#include <icmpapi.h>
#include <winsock2.h>

#pragma comment(lib, "psapi.lib")
#pragma comment(lib, "iphlpapi.lib")
#pragma comment(lib, "ws2_32.lib")

// CPU 总使用率
double GetCPUTotalPercent() {
    static ULARGE_INTEGER lastIdle, lastTotal, lastKernel;
    static int initialized = 0;
    
    FILETIME idleTime, kernelTime, userTime;
    if (!GetSystemTimes(&idleTime, &kernelTime, &userTime)) {
        return -1.0;
    }
    
    ULARGE_INTEGER idle = ((ULARGE_INTEGER)idleTime.dwHighDateTime << 32) | idleTime.dwLowDateTime;
    ULARGE_INTEGER kernel = ((ULARGE_INTEGER)kernelTime.dwHighDateTime << 32) | kernelTime.dwLowDateTime;
    ULARGE_INTEGER user = ((ULARGE_INTEGER)userTime.dwHighDateTime << 32) | userTime.dwLowDateTime;
    
    ULARGE_INTEGER total = kernel + user;
    
    if (!initialized) {
        lastIdle = idle;
        lastTotal = total;
        lastKernel = kernel;
        initialized = 1;
        return 0.0;
    }
    
    ULARGE_INTEGER idleDelta = idle - lastIdle;
    ULARGE_INTEGER totalDelta = total - lastTotal;
    
    lastIdle = idle;
    lastTotal = total;
    lastKernel = kernel;
    
    if (totalDelta.QuadPart == 0) {
        return 0.0;
    }
    
    double percent = (1.0 - ((double)idleDelta.QuadPart / (double)totalDelta.QuadPart)) * 100.0;
    if (percent < 0) percent = 0;
    if (percent > 100) percent = 100;
    
    return percent;
}

// CPU 核心数
int GetCPUCoreCount() {
    SYSTEM_INFO si;
    GetSystemInfo(&si);
    return si.dwNumberOfProcessors;
}

// 内存信息
void GetMemoryInfo(uint64_t* total, uint64_t* used, uint64_t* freeMem, double* percent) {
    MEMORYSTATUSEX ms;
    ms.dwLength = sizeof(MEMORYSTATUSEX);
    
    if (GlobalMemoryStatusEx(&ms)) {
        *total = ms.ullTotalPhys;
        *freeMem = ms.ullAvailPhys;
        *used = ms.ullTotalPhys - ms.ullAvailPhys;
        *percent = ms.dwMemoryLoad;
    } else {
        *total = 0;
        *used = 0;
        *freeMem = 0;
        *percent = 0;
    }
}

// 磁盘数量
int GetDiskCount() {
    char drives[256];
    DWORD len = GetLogicalDriveStringsA(256, drives);
    
    int count = 0;
    char* p = drives;
    while (*p) {
        UINT type = GetDriveTypeA(p);
        if (type == DRIVE_FIXED) {
            count++;
        }
        p += strlen(p) + 1;
    }
    
    return count;
}

// 获取默认网关
int GetDefaultGateway(char* buffer, int size) {
    PIP_ADAPTER_ADDRESSES adapterAddresses = NULL;
    ULONG ulOutBufLen = 15000;
    
    adapterAddresses = (IP_ADAPTER_ADDRESSES*)malloc(ulOutBufLen);
    if (!adapterAddresses) {
        return -1;
    }
    
    ULONG ret = GetAdaptersAddresses(AF_INET, GAA_FLAG_INCLUDE_GATEWAY, NULL, adapterAddresses, &ulOutBufLen);
    if (ret != NO_ERROR) {
        free(adapterAddresses);
        return -1;
    }
    
    PIP_ADAPTER_ADDRESSES adapter = adapterAddresses;
    while (adapter) {
        PIP_ADAPTER_UNICAST_ADDRESS_LH unicast = adapter->FirstUnicastAddress;
        while (unicast) {
            if (unicast->Address.lpSockaddr->sa_family == AF_INET) {
                // 有 IPv4 地址的适配器，检查是否有网关
                PIP_ADAPTER_GATEWAY_ADDRESS_LH gateway = adapter->FirstGatewayAddress;
                if (gateway && gateway->Address.lpSockaddr->sa_family == AF_INET) {
                    struct sockaddr_in* sa = (struct sockaddr_in*)gateway->Address.lpSockaddr;
                    char* ip = inet_ntoa(sa->sin_addr);
                    if (ip) {
                        strncpy(buffer, ip, size - 1);
                        buffer[size - 1] = '\0';
                        free(adapterAddresses);
                        return 0;
                    }
                }
            }
            unicast = unicast->Next;
        }
        adapter = adapter->Next;
    }
    
    free(adapterAddresses);
    return -1;
}

// Ping 实现
int Ping(const char* ip, int timeoutMs) {
    HANDLE hIcmp = IcmpCreateFile();
    if (hIcmp == INVALID_HANDLE_VALUE) {
        return -1;
    }
    
    char SendData[32] = "ICMP Echo Request";
    void* ReplyBuffer = malloc(sizeof(ICMP_ECHO_REPLY) + 32);
    
    if (!ReplyBuffer) {
        IcmpCloseHandle(hIcmp);
        return -1;
    }
    
    IN_ADDR addr;
    addr.S_un.S_addr = inet_addr(ip);
    
    DWORD status = IcmpSendEcho(hIcmp, addr, SendData, sizeof(SendData), NULL, 
                                 ReplyBuffer, sizeof(ICMP_ECHO_REPLY) + 32, timeoutMs);
    
    int latency = -1;
    if (status != 0) {
        PICMP_ECHO_REPLY echoReply = (PICMP_ECHO_REPLY)ReplyBuffer;
        if (echoReply->Status == 0) {
            latency = (int)echoReply->RoundTripTime;
        }
    }
    
    free(ReplyBuffer);
    IcmpCloseHandle(hIcmp);
    
    return latency;
}

// 进程统计
typedef struct {
    int exists;
    double cpuPercent;
    double memoryMB;
    int threads;
    int uptimeSec;
} ProcessStats;

ProcessStats GetProcessStats(const char* name) {
    ProcessStats result = {0, 0.0, 0.0, 0, 0};
    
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
    
    // 打开进程
    HANDLE hProcess = OpenProcess(PROCESS_QUERY_INFORMATION | PROCESS_VM_READ, FALSE, targetPid);
    if (!hProcess) {
        return result;
    }
    
    // 获取内存信息
    PROCESS_MEMORY_COUNTERS pmc;
    if (GetProcessMemoryInfo(hProcess, &pmc, sizeof(pmc))) {
        result.memoryMB = (double)(pmc.WorkingSetSize / 1024 / 1024);
    }
    
    // 获取运行时长
    FILETIME creationTime, exitTime, kernelTime, userTime;
    if (GetProcessTimes(hProcess, &creationTime, &exitTime, &kernelTime, &userTime)) {
        SYSTEMTIME now, creation;
        GetSystemTime(&now);
        FileTimeToSystemTime(&creationTime, &creation);
        
        // 简化计算：使用 FILETIME 差值
        ULARGE_INTEGER cTime = ((ULARGE_INTEGER)creationTime.dwHighDateTime << 32) | creationTime.dwLowDateTime;
        ULARGE_INTEGER nTime = ((ULARGE_INTEGER)((LONGLONG)now.wYear * 365 * 24 * 3600 * 10000000) << 32) | 0;
        
        // 近似计算秒数
        result.uptimeSec = (int)((nTime.QuadPart - cTime.QuadPart) / 10000000);
    }
    
    // CPU 使用率（简化版本，需要两次采样计算差值）
    // 这里返回瞬时值，实际应该在 Golang 层计算差值
    FILETIME kt, ut, now, st;
    GetProcessTimes(hProcess, &creationTime, &exitTime, &kt, &ut);
    GetSystemTimes(&now, &st, &kt);
    
    ULARGE_INTEGER pKernel = ((ULARGE_INTEGER)kt.dwHighDateTime << 32) | kt.dwLowDateTime;
    ULARGE_INTEGER pUser = ((ULARGE_INTEGER)ut.dwHighDateTime << 32) | ut.dwLowDateTime;
    ULARGE_INTEGER pTotal = pKernel + pUser;
    
    // 简化：返回 0，在 Golang 层通过两次采样计算
    result.cpuPercent = 0.0;
    
    CloseHandle(hProcess);
    return result;
}
*/
import "C"
import (
	"sync"
	"time"
)

var (
	lastProcessCPU   = make(map[string]float64)
	lastProcessTime  = make(map[string]time.Time)
	processCPULock   sync.Mutex
)

// GetCPUTotalPercent 获取 CPU 总使用率
func GetCPUTotalPercent() float64 {
	return float64(C.GetCPUTotalPercent())
}

// GetCPUCoreCount 获取 CPU 核心数
func GetCPUCoreCount() int {
	return int(C.GetCPUCoreCount())
}

// GetMemoryInfo 获取内存信息
func GetMemoryInfo() (total, used, free uint64, percent float64) {
	var cTotal, cUsed, cFree C.uint64_t
	var cPercent C.double
	
	C.GetMemoryInfo(&cTotal, &cUsed, &cFree, &cPercent)
	
	return uint64(cTotal), uint64(cUsed), uint64(cFree), float64(cPercent)
}

// GetDiskCount 获取磁盘数量
func GetDiskCount() int {
	return int(C.GetDiskCount())
}

// GetDefaultGateway 获取默认网关 IP
func GetDefaultGateway() string {
	buffer := make([]byte, 256)
	ret := C.GetDefaultGateway((*C.char)(&buffer[0]), C.int(len(buffer)))
	if ret != 0 {
		return ""
	}
	return string(buffer[:len(buffer)-1])
}

// Ping 执行 Ping 操作
func Ping(ip string, timeoutMs int) int {
	cIP := C.CString(ip)
	defer C.free(unsafe.Pointer(cIP))
	
	return int(C.Ping(cIP, C.int(timeoutMs)))
}

// ProcessStats 进程统计信息
type ProcessStats struct {
	Exists      bool
	CPUPercent  float64
	MemoryMB    float64
	Threads     int
	UptimeSec   int
}

// GetProcessStats 获取进程统计信息
func GetProcessStats(name string) ProcessStats {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	
	cStats := C.GetProcessStats(cName)
	
	stats := ProcessStats{
		Exists:    cStats.exists != 0,
		MemoryMB:  float64(cStats.memoryMB),
		Threads:   int(cStats.threads),
		UptimeSec: int(cStats.uptimeSec),
	}
	
	// 在 Golang 层计算 CPU 使用率（通过两次采样）
	if stats.Exists {
		processCPULock.Lock()
		defer processCPULock.Unlock()
		
		now := time.Now()
		
		// 计算 CPU 时间差值
		totalTime := float64(cStats.uptimeSec)
		if lastTime, ok := lastProcessTime[name]; ok {
			delta := now.Sub(lastTime).Seconds()
			if delta > 0 {
				// 简化计算：假设进程 CPU 时间与系统时间同步增长
				// 实际需要更精确的计算
				if lastCPU, ok := lastProcessCPU[name]; ok {
					// 这里需要一个更复杂的实现来准确计算进程 CPU
					// 暂时返回 0，后续优化
					stats.CPUPercent = 0
				}
			}
		}
		
		lastProcessCPU[name] = stats.CPUPercent
		lastProcessTime[name] = now
	}
	
	return stats
}
