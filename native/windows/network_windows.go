//go:build windows
// +build windows

package windows

/*
#include <windows.h>
#include <iphlpapi.h>
#include <icmpapi.h>
#include <winsock2.h>

#pragma comment(lib, "iphlpapi.lib")
#pragma comment(lib, "ws2_32.lib")

// Traceroute 结果
typedef struct {
    int hop;
    char ip[64];
    int latency;
} HopResult;

// Traceroute 实现
int Traceroute(const char* targetIp, int maxHops, HopResult* results, int resultSize) {
    WSADATA wsaData;
    if (WSAStartup(MAKEWORD(2, 2), &wsaData) != 0) {
        return -1;
    }
    
    HANDLE hIcmp = IcmpCreateFile();
    if (hIcmp == INVALID_HANDLE_VALUE) {
        WSACleanup();
        return -1;
    }
    
    IN_ADDR addr;
    addr.S_un.S_addr = inet_addr(targetIp);
    
    char SendData[32] = "ICMP Echo";
    void* ReplyBuffer = malloc(sizeof(ICMP_ECHO_REPLY) + 32);
    
    int hopsCompleted = 0;
    
    for (int ttl = 1; ttl <= maxHops && hopsCompleted < resultSize; ttl++) {
        // 设置 TTL
        IP_OPTION_INFORMATION options;
        options.Ttl = (UCHAR)ttl;
        options.Tos = 0;
        options.Flags = 0;
        options.OptionsSize = 0;
        options.OptionsData = NULL;
        
        DWORD status = IcmpSendEcho2(hIcmp, NULL, NULL, NULL,
                                      addr, SendData, sizeof(SendData), &options,
                                      ReplyBuffer, sizeof(ICMP_ECHO_REPLY) + 32,
                                      3000); // 3 秒超时
        
        PICMP_ECHO_REPLY echoReply = (PICMP_ECHO_REPLY)ReplyBuffer;
        
        results[hopsCompleted].hop = ttl;
        
        if (status != 0 && echoReply->Status == 0) {
            // 成功到达
            struct in_addr replyAddr;
            replyAddr.S_un.S_addr = echoReply->Address;
            char* ipStr = inet_ntoa(replyAddr);
            
            if (ipStr) {
                strncpy(results[hopsCompleted].ip, ipStr, 63);
                results[hopsCompleted].ip[63] = '\0';
            } else {
                strcpy(results[hopsCompleted].ip, "*");
            }
            
            results[hopsCompleted].latency = (int)echoReply->RoundTripTime;
            hopsCompleted++;
            
            // 如果到达目标，结束
            if (replyAddr.S_un.S_addr == addr.S_un.S_addr) {
                break;
            }
        } else {
            // 超时或错误
            strcpy(results[hopsCompleted].ip, "*");
            results[hopsCompleted].latency = -1;
            hopsCompleted++;
        }
    }
    
    free(ReplyBuffer);
    IcmpCloseHandle(hIcmp);
    WSACleanup();
    
    return hopsCompleted;
}
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// HopResult Traceroute 跳结果
type HopResult struct {
	Hop     int
	IP      string
	Latency int // -1 表示超时
}

// Traceroute 执行路由追踪
func Traceroute(targetIP string, maxHops int) ([]HopResult, error) {
	cTargetIP := C.CString(targetIP)
	defer C.free(unsafe.Pointer(cTargetIP))
	
	resultSize := maxHops
	results := make([]C.HopResult, resultSize)
	
	hopsCount := int(C.Traceroute(cTargetIP, C.int(maxHops), (*C.HopResult)(unsafe.Pointer(&results[0])), C.int(resultSize)))
	
	if hopsCount < 0 {
		return nil, fmt.Errorf("traceroute failed")
	}
	
	var hopResults []HopResult
	for i := 0; i < hopsCount; i++ {
		hopResults = append(hopResults, HopResult{
			Hop:     int(results[i].hop),
			IP:      C.GoString(&results[i].ip[0]),
			Latency: int(results[i].latency),
		})
	}
	
	return hopResults, nil
}

// NetworkDiagnosis 网络诊断结果
type NetworkDiagnosis struct {
	Gateway       string
	GatewayStatus string
	GatewayLatency int
	DNSStatus     string
	DNSLatency    int
	InternetStatus string
	InternetLatency int
	TracerouteHops []HopResult
	FailHop       int
	ProblemType   string
}

// DiagnoseNetwork 完整网络诊断
func DiagnoseNetwork(gatewayIP string) *NetworkDiagnosis {
	result := &NetworkDiagnosis{
		Gateway: gatewayIP,
	}
	
	// 1. Ping 网关
	gwLatency := Ping(gatewayIP, 1000)
	if gwLatency > 0 {
		result.GatewayStatus = "ok"
		result.GatewayLatency = gwLatency
	} else {
		result.GatewayStatus = "fail"
		result.GatewayLatency = -1
	}
	
	// 2. Ping DNS
	dnsLatency := Ping("223.5.5.5", 2000)
	if dnsLatency > 0 {
		result.DNSStatus = "ok"
		result.DNSLatency = dnsLatency
	} else {
		result.DNSStatus = "fail"
		result.DNSLatency = -1
	}
	
	// 3. Ping 互联网
	internetLatency := Ping("qq.com", 3000)
	if internetLatency > 0 {
		result.InternetStatus = "ok"
		result.InternetLatency = internetLatency
	} else {
		result.InternetStatus = "fail"
		result.InternetLatency = -1
		
		// 4. 如果互联网失败，触发 Traceroute
		hops, err := Traceroute("qq.com", 30)
		if err == nil {
			result.TracerouteHops = hops
			
			// 找到第一个失败的跳
			for i, hop := range hops {
				if hop.Latency < 0 {
					result.FailHop = hop.Hop
					
					// 判断问题类型
					if i == 0 {
						result.ProblemType = "local_network"
					} else if i < 3 {
						result.ProblemType = "isp_network"
					} else {
						result.ProblemType = "remote_network"
					}
					break
				}
			}
		}
	}
	
	return result
}
