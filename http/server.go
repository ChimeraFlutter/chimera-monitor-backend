package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"chimera-monitor-backend/core"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源（生产环境应该限制）
	},
}

// wsManager WebSocket 管理器引用
var wsManager *core.WebSocketManager

// StartServer 启动 HTTP 服务器
func StartServer(port int) error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	
	// 初始化 WebSocket 管理器引用
	wsManager = core.GetWSManager()
	
	// 注册路由
	registerRoutes(r)
	
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("[HTTP] Server listening on %s\n", addr)
	
	return r.Run(addr)
}

// StartWebSocket 启动 WebSocket 服务器（与 HTTP 共用端口）
func StartWebSocket(port int) error {
	// WebSocket 已经在 HTTP 服务器中通过 /ws 端点提供
	// 此函数仅用于兼容性，实际不需要单独启动
	fmt.Printf("[WebSocket] Available at ws://localhost:%d/ws\n", port)
	return nil
}

// registerRoutes 注册路由
func registerRoutes(r *gin.Engine) {
	// 健康检查
	r.GET("/health", handleHealthCheck)
	
	// WebSocket 端点
	r.GET("/ws", handleWebSocket)
	
	// API 路由组
	api := r.Group("/api")
	{
		// Trace 相关
		api.POST("/trace/start", handleStartTrace)
		api.POST("/trace/end", handleEndTrace)
		api.POST("/span/start", handleStartSpan)
		api.POST("/span/end", handleEndSpan)
		
		// 网络追踪
		api.POST("/network/track", handleTrackNetwork)
		
		// 查询接口（Dashboard 使用）
		api.GET("/metrics/realtime", handleGetRealtimeMetrics)
		api.GET("/traces/:traceId", handleGetTraceDetail)
		api.GET("/traces", handleQueryTraces)
	}
}

// handleHealthCheck 健康检查
func handleHealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"message": "Chimera Monitor Backend is running",
	})
}

// handleWebSocket WebSocket 连接处理
func handleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Printf("[WebSocket] Upgrade failed: %v\n", err)
		return
	}
	defer conn.Close()
	
	fmt.Println("[WebSocket] Client connected")
	
	// 将连接添加到 WebSocket 管理器
	if wsManager != nil {
		wsManager.AddClient(conn)
		defer wsManager.RemoveClient(conn)
	}
	
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			fmt.Printf("[WebSocket] Read error: %v\n", err)
			break
		}
		
		fmt.Printf("[WebSocket] Received: %s\n", string(message))
		
		// 处理 WebSocket 消息
		if err := handleWebSocketMessage(conn, messageType, message); err != nil {
			fmt.Printf("[WebSocket] Handle message error: %v\n", err)
			break
		}
	}
}

// handleWebSocketMessage 处理 WebSocket 消息
func handleWebSocketMessage(conn *websocket.Conn, messageType int, message []byte) error {
	var req struct {
		RequestID string      `json:"requestId"`
		Method    string      `json:"method"`
		Params    interface{} `json:"params"`
	}
	
	if err := json.Unmarshal(message, &req); err != nil {
		return sendWebSocketError(conn, "Invalid JSON", "")
	}
	
	var result interface{}
	var err error
	
	switch req.Method {
	case "init":
		result, err = handleInit(req.Params)
	case "startTrace":
		result, err = handleWSSStartTrace(req.Params)
	case "startSpan":
		result, err = handleWSSStartSpan(req.Params)
	case "endSpan":
		err = handleWSEndSpan(req.Params)
	case "endTrace":
		err = handleWSEndTrace(req.Params)
	case "trackNetwork":
		handleWSTrackNetwork(req.Params)
		result = "ok"
	case "shutdown":
		// 关闭连接
		conn.Close()
		return nil
	default:
		return sendWebSocketError(conn, "Unknown method", req.RequestID)
	}
	
	if err != nil {
		return sendWebSocketError(conn, err.Error(), req.RequestID)
	}
	
	return sendWebSocketResponse(conn, result, req.RequestID)
}

func sendWebSocketResponse(conn *websocket.Conn, result interface{}, requestID string) error {
	response := map[string]interface{}{
		"requestId": requestID,
		"result":    result,
	}
	return conn.WriteJSON(response)
}

func sendWebSocketError(conn *websocket.Conn, errorMsg string, requestID string) error {
	response := map[string]interface{}{
		"requestId": requestID,
		"error":     errorMsg,
	}
	return conn.WriteJSON(response)
}

// handleInit 处理初始化请求
func handleInit(params interface{}) (interface{}, error) {
	// TODO: 保存配置信息
	fmt.Printf("[API] Init with params: %+v\n", params)
	return "initialized", nil
}

// handleStartTrace 处理开始 Trace 请求
func handleStartTrace(c *gin.Context) {
	var req struct {
		TraceType string                 `json:"traceType"`
		Metadata  map[string]interface{} `json:"metadata"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// 生成 Trace ID（简单实现，应该用 UUID）
	traceID := fmt.Sprintf("trace_%d", time.Now().UnixNano())
	
	// 调用核心层
	core.HandleStartTrace(traceID, req.TraceType, req.Metadata)
	
	c.JSON(http.StatusOK, gin.H{
		"traceId": traceID,
	})
}

// handleEndTrace 处理结束 Trace 请求
func handleEndTrace(c *gin.Context) {
	var req struct {
		TraceID string `json:"traceId"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	core.HandleEndTrace(req.TraceID)
	
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleStartSpan 处理开始 Span 请求
func handleStartSpan(c *gin.Context) {
	var req struct {
		TraceID      string `json:"traceId"`
		SpanName     string `json:"spanName"`
		ParentSpanID string `json:"parentSpanId"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// 生成 Span ID
	spanID := fmt.Sprintf("span_%d", time.Now().UnixNano())
	
	core.HandleStartSpan(req.TraceID, spanID, req.SpanName, req.ParentSpanID)
	
	c.JSON(http.StatusOK, gin.H{
		"spanId": spanID,
	})
}

// handleEndSpan 处理结束 Span 请求
func handleEndSpan(c *gin.Context) {
	var req struct {
		TraceID string `json:"traceId"`
		SpanID  string `json:"spanId"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	core.HandleEndSpan(req.TraceID, req.SpanID)
	
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleTrackNetwork 处理网络追踪请求
func handleTrackNetwork(c *gin.Context) {
	var req struct {
		CallID       string  `json:"callId"`
		URL          string  `json:"url"`
		Method       string  `json:"method"`
		StartTime    int64   `json:"startTime"`
		EndTime      int64   `json:"endTime"`
		StatusCode   *int    `json:"statusCode"`
		ErrorMessage *string `json:"errorMessage"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	core.HandleTrackNetwork(
		req.CallID,
		req.URL,
		req.Method,
		req.StartTime,
		req.EndTime,
		req.StatusCode,
		req.ErrorMessage,
	)
	
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleGetRealtimeMetrics 获取实时指标
func handleGetRealtimeMetrics(c *gin.Context) {
	// TODO: 从 metrics_live 表查询最近 5 分钟的数据
	c.JSON(http.StatusOK, gin.H{
		"cpu":           0.0,
		"memory":        0.0,
		"gatewayPing":   0,
		"dnsPing":       0,
		"internetPing":  0,
	})
}

// handleGetTraceDetail 获取 Trace 详情
func handleGetTraceDetail(c *gin.Context) {
	traceID := c.Param("traceId")
	
	// TODO: 从数据库查询 Trace 和 Spans
	c.JSON(http.StatusOK, gin.H{
		"traceId": traceID,
		"spans":   []interface{}{},
	})
}

// handleQueryTraces 查询 Traces
func handleQueryTraces(c *gin.Context) {
	// TODO: 支持分页、过滤、时间范围查询
	c.JSON(http.StatusOK, gin.H{
		"traces": []interface{}{},
		"total":  0,
	})
}

// WebSocket 消息处理辅助函数
func handleWSSStartTrace(params interface{}) (interface{}, error) {
	// TODO: 解析参数并调用 core.HandleStartTrace
	return "trace_xxx", nil
}

func handleWSSStartSpan(params interface{}) (interface{}, error) {
	// TODO: 解析参数并调用 core.HandleStartSpan
	return "span_xxx", nil
}

func handleWSEndSpan(params interface{}) error {
	// TODO: 解析参数并调用 core.HandleEndSpan
	return nil
}

func handleWSEndTrace(params interface{}) error {
	// TODO: 解析参数并调用 core.HandleEndTrace
	return nil
}

func handleWSTrackNetwork(params interface{}) {
	// TODO: 解析参数并调用 core.HandleTrackNetwork
}
