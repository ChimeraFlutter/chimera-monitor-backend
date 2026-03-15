package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"unsafe"

	"chimera-monitor-backend/core"
)

//export Init
func Init(configJson *C.char) C.int {
	configStr := C.GoString(configJson)
	
	var config core.MonitorConfig
	if err := json.Unmarshal([]byte(configStr), &config); err != nil {
		fmt.Printf("[FFI] Init failed: %v\n", err)
		return C.int(-1)
	}
	
	if err := core.Initialize(config); err != nil {
		fmt.Printf("[FFI] Core init failed: %v\n", err)
		return C.int(-2)
	}
	
	fmt.Println("[FFI] Initialized successfully")
	return C.int(0)
}

//export StartTrace
func StartTrace(traceType, metadataJson *C.char) *C.char {
	traceTypeStr := C.GoString(traceType)
	metadataStr := C.GoString(metadataJson)
	
	var metadata map[string]interface{}
	if metadataStr != "{}" && metadataStr != "" {
		json.Unmarshal([]byte(metadataStr), &metadata)
	}
	
	// 生成 Trace ID（简单实现）
	traceID := fmt.Sprintf("trace_%d", time.Now().UnixNano())
	
	core.HandleStartTrace(traceID, traceTypeStr, metadata)
	
	result := C.CString(traceID)
	defer C.free(unsafe.Pointer(result))
	return result
}

//export StartSpan
func StartSpan(traceId, spanName, parentSpanId *C.char) *C.char {
	traceIDStr := C.GoString(traceId)
	spanNameStr := C.GoString(spanName)
	parentSpanIDStr := C.GoString(parentSpanId)
	
	// 生成 Span ID
	spanID := fmt.Sprintf("span_%d", time.Now().UnixNano())
	
	core.HandleStartSpan(traceIDStr, spanID, spanNameStr, parentSpanIDStr)
	
	result := C.CString(spanID)
	defer C.free(unsafe.Pointer(result))
	return result
}

//export EndSpan
func EndSpan(traceId, spanId *C.char) {
	traceIDStr := C.GoString(traceId)
	spanIDStr := C.GoString(spanId)
	
	core.HandleEndSpan(traceIDStr, spanIDStr)
}

//export EndTrace
func EndTrace(traceId *C.char) {
	traceIDStr := C.GoString(traceId)
	
	core.HandleEndTrace(traceIDStr)
}

//export TrackNetwork
func TrackNetwork(recordJson *C.char) {
	recordStr := C.GoString(recordJson)
	
	var record struct {
		CallID       string  `json:"callId"`
		URL          string  `json:"url"`
		Method       string  `json:"method"`
		StartTime    int64   `json:"startTime"`
		EndTime      int64   `json:"endTime"`
		StatusCode   *int    `json:"statusCode"`
		ErrorMessage *string `json:"errorMessage"`
	}
	
	if err := json.Unmarshal([]byte(recordStr), &record); err != nil {
		fmt.Printf("[FFI] TrackNetwork failed: %v\n", err)
		return
	}
	
	core.HandleTrackNetwork(
		record.CallID,
		record.URL,
		record.Method,
		record.StartTime,
		record.EndTime,
		record.StatusCode,
		record.ErrorMessage,
	)
}

//export Shutdown
func Shutdown() {
	core.Shutdown()
}

// 需要 main 函数来支持 c-shared 编译
func main() {}
