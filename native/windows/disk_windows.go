//go:build windows
// +build windows

package windows

/*
#include <windows.h>

typedef struct {
    char mount[10];
    double totalGB;
    double freeGB;
    double freePercent;
} DiskInfo;

int GetDiskInfo(int index, DiskInfo* info) {
    char drives[256];
    DWORD len = GetLogicalDriveStringsA(256, drives);
    
    int count = 0;
    char* p = drives;
    while (*p) {
        UINT type = GetDriveTypeA(p);
        if (type == DRIVE_FIXED) {
            if (count == index) {
                // 找到目标磁盘
                strncpy(info->mount, p, 9);
                info->mount[9] = '\0';
                
                ULARGE_INTEGER freeBytesAvailableToCaller, totalNumberOfBytes, totalNumberOfFreeBytes;
                if (GetDiskFreeSpaceExA(p, &freeBytesAvailableToCaller, &totalNumberOfBytes, &totalNumberOfFreeBytes)) {
                    info->totalGB = (double)totalNumberOfBytes.QuadPart / (1024.0 * 1024.0 * 1024.0);
                    info->freeGB = (double)totalNumberOfFreeBytes.QuadPart / (1024.0 * 1024.0 * 1024.0);
                    info->freePercent = ((double)totalNumberOfFreeBytes.QuadPart / (double)totalNumberOfBytes.QuadPart) * 100.0;
                    return 0;
                }
                return -1;
            }
            count++;
        }
        p += strlen(p) + 1;
    }
    
    return -1;
}
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// DiskInfo 磁盘信息
type DiskInfo struct {
	Mount       string  // 挂载点（如 C:\）
	TotalGB     float64 // 总空间（GB）
	FreeGB      float64 // 可用空间（GB）
	FreePercent float64 // 可用百分比
}

// GetAllDisks 获取所有磁盘信息
func GetAllDisks() []DiskInfo {
	var disks []DiskInfo
	
	count := int(C.GetDiskCount())
	for i := 0; i < count; i++ {
		var cInfo C.DiskInfo
		ret := C.GetDiskInfo(C.int(i), &cInfo)
		if ret == 0 {
			info := DiskInfo{
				Mount:       C.GoString(&cInfo.mount[0]),
				TotalGB:     float64(cInfo.totalGB),
				FreeGB:      float64(cInfo.freeGB),
				FreePercent: float64(cInfo.freePercent),
			}
			disks = append(disks, info)
		}
	}
	
	return disks
}

// CheckDiskAlert 检查磁盘告警
func CheckDiskAlert(freePercent float64) (level string, message string, shouldAlert bool) {
	if freePercent < 5 {
		return "critical", fmt.Sprintf("C 盘空间危急 %.0f%%", freePercent), true
	} else if freePercent < 10 {
		return "error", fmt.Sprintf("C 盘空间严重不足 %.0f%%", freePercent), true
	} else if freePercent < 25 {
		return "warning", fmt.Sprintf("C 盘空间不足 %.0f%%", freePercent), true
	}
	return "", "", false
}
