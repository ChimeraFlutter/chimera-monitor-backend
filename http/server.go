package httpserver

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"chimera-monitor-backend/core"
	"chimera-monitor-backend/native/windows"
	"chimera-monitor-backend/storage"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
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

	// CORS 中间件（允许前端跨域访问）
	r.Use(corsMiddleware())

	// 初始化 WebSocket 管理器引用
	wsManager = core.GetWSManager()

	// 注册路由
	registerRoutes(r)

	// 嵌入式前端（/monitor 路径）
	r.GET("/monitor/*filepath", ServeFrontend)
	r.GET("/monitor", ServeFrontend)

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
		// 认证
		api.POST("/auth/login", handleLogin)

		// Trace 相关
		api.POST("/trace/start", handleStartTrace)
		api.POST("/trace/end", handleEndTrace)
		api.POST("/span/start", handleStartSpan)
		api.POST("/span/end", handleEndSpan)

		// 网络追踪
		api.POST("/network/track", handleTrackNetwork)

		// 查询接口（Dashboard 使用）
		api.GET("/metrics/system", handleGetSystemMetrics)
		api.GET("/metrics/realtime", handleGetRealtimeMetrics)
		api.GET("/process/list", handleGetProcessList)
		api.GET("/traces/slow", handleGetSlowRequests)
		api.GET("/traces/:traceId", handleGetTraceDetail)
		api.GET("/traces", handleQueryTraces)
		api.GET("/alerts", handleGetAlerts)
		api.POST("/report/generate", handleGenerateReport)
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

// handleGetRealtimeMetrics 获取实时指标（最近 5 分钟）
func handleGetRealtimeMetrics(c *gin.Context) {
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		c.JSON(http.StatusOK, gin.H{"metrics": []interface{}{}, "network": []interface{}{}})
		return
	}

	cutoff := time.Now().Add(-5 * time.Minute).UnixMilli()

	// 查询系统指标
	metricRows, _ := todayDB.Query(`
		SELECT timestamp, cpu_total, memory_percent FROM metrics_live
		WHERE timestamp >= ? ORDER BY timestamp`, cutoff)

	metrics := make([]map[string]interface{}, 0)
	if metricRows != nil {
		defer metricRows.Close()
		for metricRows.Next() {
			var ts int64
			var cpu, mem float64
			metricRows.Scan(&ts, &cpu, &mem)
			metrics = append(metrics, map[string]interface{}{
				"timestamp": ts, "cpu": cpu, "memory": mem,
			})
		}
	}

	// 查询网络指标
	netRows, _ := todayDB.Query(`
		SELECT timestamp, gateway_latency, dns_latency, internet_latency FROM network_live
		WHERE timestamp >= ? ORDER BY timestamp`, cutoff)

	network := make([]map[string]interface{}, 0)
	if netRows != nil {
		defer netRows.Close()
		for netRows.Next() {
			var ts int64
			var gw, dns, inet int
			netRows.Scan(&ts, &gw, &dns, &inet)
			network = append(network, map[string]interface{}{
				"timestamp": ts, "gateway": gw, "dns": dns, "internet": inet,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"metrics": metrics, "network": network})
}

// handleGetTraceDetail 获取 Trace 详情
func handleGetTraceDetail(c *gin.Context) {
	traceID := c.Param("traceId")

	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "database not available"})
		return
	}

	var traceType, status string
	var startTime int64
	var endTime, duration sql.NullInt64
	var metadata sql.NullString

	err := todayDB.QueryRow(`
		SELECT trace_type, start_time, end_time, status, duration, metadata
		FROM traces WHERE trace_id = ?`, traceID).Scan(&traceType, &startTime, &endTime, &status, &duration, &metadata)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trace not found"})
		return
	}

	trace := gin.H{
		"traceId":   traceID,
		"traceType": traceType,
		"startTime": startTime,
		"status":    status,
	}
	if endTime.Valid {
		trace["endTime"] = endTime.Int64
	}
	if duration.Valid {
		trace["duration"] = duration.Int64
	}
	if metadata.Valid {
		trace["metadata"] = metadata.String
	}

	// 查询 Spans
	spanRows, err := todayDB.Query(`
		SELECT span_id, span_name, parent_span_id, start_time, end_time, status, duration
		FROM spans WHERE trace_id = ? ORDER BY start_time`, traceID)
	spans := make([]map[string]interface{}, 0)
	if err == nil {
		defer spanRows.Close()
		for spanRows.Next() {
			var spanID, spanName, spanStatus string
			var parentSpanID sql.NullString
			var spanStart int64
			var spanEnd, spanDuration sql.NullInt64
			spanRows.Scan(&spanID, &spanName, &parentSpanID, &spanStart, &spanEnd, &spanStatus, &spanDuration)

			span := map[string]interface{}{
				"spanId": spanID, "spanName": spanName, "startTime": spanStart, "status": spanStatus,
			}
			if parentSpanID.Valid {
				span["parentSpanId"] = parentSpanID.String
			}
			if spanEnd.Valid {
				span["endTime"] = spanEnd.Int64
			}
			if spanDuration.Valid {
				span["duration"] = spanDuration.Int64
			}
			spans = append(spans, span)
		}
	}
	trace["spans"] = spans

	c.JSON(http.StatusOK, trace)
}

// handleQueryTraces 查询 Traces
func handleQueryTraces(c *gin.Context) {
	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		c.JSON(http.StatusOK, gin.H{"traces": []interface{}{}, "total": 0})
		return
	}

	limitStr := c.DefaultQuery("limit", "20")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	traceType := c.Query("traceType")
	status := c.Query("status")

	query := "SELECT trace_id, trace_type, start_time, end_time, status, duration FROM traces"
	var conditions []string
	var args []interface{}

	if traceType != "" {
		conditions = append(conditions, "trace_type = ?")
		args = append(args, traceType)
	}
	if status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, status)
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY start_time DESC LIMIT ?"
	args = append(args, limit)

	rows, err := todayDB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	traces := make([]map[string]interface{}, 0)
	for rows.Next() {
		var trID, trType, trStatus string
		var trStart int64
		var trEnd, trDuration sql.NullInt64
		rows.Scan(&trID, &trType, &trStart, &trEnd, &trStatus, &trDuration)

		t := map[string]interface{}{
			"traceId": trID, "traceType": trType, "startTime": trStart, "status": trStatus,
		}
		if trEnd.Valid {
			t["endTime"] = trEnd.Int64
		}
		if trDuration.Valid {
			t["duration"] = trDuration.Int64
		}
		traces = append(traces, t)
	}

	var total int
	todayDB.QueryRow("SELECT COUNT(*) FROM traces").Scan(&total)

	c.JSON(http.StatusOK, gin.H{"traces": traces, "total": total})
}

// WebSocket 消息处理辅助函数
func handleWSSStartTrace(params interface{}) (interface{}, error) {
	p, ok := params.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid params")
	}
	traceType, _ := p["traceType"].(string)
	metadata, _ := p["metadata"].(map[string]interface{})
	traceID := fmt.Sprintf("trace_%d", time.Now().UnixNano())
	core.HandleStartTrace(traceID, traceType, metadata)
	return traceID, nil
}

func handleWSSStartSpan(params interface{}) (interface{}, error) {
	p, ok := params.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid params")
	}
	traceID, _ := p["traceId"].(string)
	spanName, _ := p["spanName"].(string)
	parentSpanID, _ := p["parentSpanId"].(string)
	spanID := fmt.Sprintf("span_%d", time.Now().UnixNano())
	core.HandleStartSpan(traceID, spanID, spanName, parentSpanID)
	return spanID, nil
}

func handleWSEndSpan(params interface{}) error {
	p, ok := params.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid params")
	}
	traceID, _ := p["traceId"].(string)
	spanID, _ := p["spanId"].(string)
	core.HandleEndSpan(traceID, spanID)
	return nil
}

func handleWSEndTrace(params interface{}) error {
	p, ok := params.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid params")
	}
	traceID, _ := p["traceId"].(string)
	core.HandleEndTrace(traceID)
	return nil
}

func handleWSTrackNetwork(params interface{}) {
	p, ok := params.(map[string]interface{})
	if !ok {
		return
	}
	callID, _ := p["callId"].(string)
	url, _ := p["url"].(string)
	method, _ := p["method"].(string)
	startTime, _ := p["startTime"].(float64)
	endTime, _ := p["endTime"].(float64)
	var statusCode *int
	var errorMessage *string
	if sc, ok := p["statusCode"].(float64); ok {
		scInt := int(sc)
		statusCode = &scInt
	}
	if em, ok := p["errorMessage"].(string); ok {
		errorMessage = &em
	}
	core.HandleTrackNetwork(callID, url, method, int64(startTime), int64(endTime), statusCode, errorMessage)
}

// --- 新增 API 处理函数 ---

// corsMiddleware CORS 中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// handleLogin 用户登录
func handleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 简单认证（生产环境应使用数据库）
	if req.Username == "admin" && req.Password == "chimera2025" {
		token := fmt.Sprintf("chimera-token-%d", time.Now().UnixNano())
		c.JSON(http.StatusOK, gin.H{
			"token":    token,
			"username": req.Username,
			"role":     "admin",
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
}

// handleGetSystemMetrics 获取系统实时指标
func handleGetSystemMetrics(c *gin.Context) {
	cpuTotal := windows.GetCPUTotalPercent()
	cpuCores := windows.GetCPUCoreCount()
	memTotal, memUsed, memFree, memPercent := windows.GetMemoryInfo()
	disks := windows.GetAllDisks()

	diskInfos := make([]map[string]interface{}, 0, len(disks))
	for _, d := range disks {
		diskInfos = append(diskInfos, map[string]interface{}{
			"mount": d.Mount, "totalGB": d.TotalGB, "freeGB": d.FreeGB, "freePercent": d.FreePercent,
		})
	}

	// 网络延迟
	var gwLatency, dnsLatency, inetLatency int
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.QueryRow(`
			SELECT gateway_latency, dns_latency, internet_latency
			FROM network_live ORDER BY timestamp DESC LIMIT 1
		`).Scan(&gwLatency, &dnsLatency, &inetLatency)
	}

	c.JSON(http.StatusOK, gin.H{
		"cpu": gin.H{
			"total": cpuTotal,
			"cores": cpuCores,
		},
		"memory": gin.H{
			"totalBytes": memTotal,
			"usedBytes":  memUsed,
			"freeBytes":  memFree,
			"percent":    memPercent,
		},
		"disk": diskInfos,
		"network": gin.H{
			"gatewayLatency":  gwLatency,
			"dnsLatency":      dnsLatency,
			"internetLatency": inetLatency,
		},
		"timestamp": time.Now().UnixMilli(),
	})
}

// handleGetProcessList 获取进程列表
func handleGetProcessList(c *gin.Context) {
	processNames := []string{
		"CXJPos.exe",
		"CXJBackend.exe",
		"nginx.exe",
		"mysqld.exe",
	}

	processList := make([]map[string]interface{}, 0, len(processNames))
	for _, name := range processNames {
		stats := windows.GetProcessStats(name)
		processList = append(processList, map[string]interface{}{
			"name": name, "exists": stats.Exists,
			"cpuPercent": stats.CPUPercent, "memoryMB": stats.MemoryMB,
			"threads": stats.Threads, "uptimeSec": stats.UptimeSec,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"processes": processList,
		"timestamp": time.Now().UnixMilli(),
	})
}

// handleGetSlowRequests 获取慢请求
func handleGetSlowRequests(c *gin.Context) {
	thresholdStr := c.DefaultQuery("threshold", "3000")
	limitStr := c.DefaultQuery("limit", "50")
	threshold, _ := strconv.Atoi(thresholdStr)
	limit, _ := strconv.Atoi(limitStr)
	if threshold <= 0 {
		threshold = 3000
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	todayDB := storage.GetTodayDB()
	if todayDB == nil {
		c.JSON(http.StatusOK, gin.H{"requests": []interface{}{}, "total": 0, "threshold": threshold})
		return
	}

	rows, err := todayDB.Query(`
		SELECT call_id, url, method, start_time, end_time, duration, status_code, error_message
		FROM network_records WHERE duration >= ?
		ORDER BY duration DESC LIMIT ?`, threshold, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	requests := make([]map[string]interface{}, 0)
	for rows.Next() {
		var callID, url, method string
		var startTime, endTime, duration int64
		var statusCode sql.NullInt64
		var errorMsg sql.NullString
		rows.Scan(&callID, &url, &method, &startTime, &endTime, &duration, &statusCode, &errorMsg)

		req := map[string]interface{}{
			"callId": callID, "url": url, "method": method,
			"startTime": startTime, "endTime": endTime, "duration": duration,
		}
		if statusCode.Valid {
			req["statusCode"] = statusCode.Int64
		}
		if errorMsg.Valid {
			req["error"] = errorMsg.String
		}
		requests = append(requests, req)
	}

	var total int
	todayDB.QueryRow(`SELECT COUNT(*) FROM network_records WHERE duration >= ?`, threshold).Scan(&total)

	c.JSON(http.StatusOK, gin.H{"requests": requests, "total": total, "threshold": threshold})
}

// handleGetAlerts 获取告警列表
func handleGetAlerts(c *gin.Context) {
	status := c.DefaultQuery("status", "active")

	mainDB := storage.GetMainDB()
	if mainDB == nil {
		c.JSON(http.StatusOK, gin.H{"alerts": []interface{}{}, "total": 0})
		return
	}

	var query string
	switch status {
	case "active":
		query = `SELECT id, timestamp, level, type, message, value, threshold, resolved FROM alerts WHERE resolved = 0 ORDER BY timestamp DESC LIMIT 100`
	case "resolved":
		query = `SELECT id, timestamp, level, type, message, value, threshold, resolved FROM alerts WHERE resolved = 1 ORDER BY timestamp DESC LIMIT 100`
	default:
		query = `SELECT id, timestamp, level, type, message, value, threshold, resolved FROM alerts ORDER BY timestamp DESC LIMIT 100`
	}

	rows, err := mainDB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	alerts := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, ts int64
		var level, aType, message string
		var value, threshold float64
		var resolved int
		rows.Scan(&id, &ts, &level, &aType, &message, &value, &threshold, &resolved)
		alerts = append(alerts, map[string]interface{}{
			"id": id, "timestamp": ts, "level": level, "type": aType,
			"message": message, "value": value, "threshold": threshold,
			"resolved": resolved == 1,
		})
	}

	c.JSON(http.StatusOK, gin.H{"alerts": alerts, "total": len(alerts), "status": status})
}

// handleGenerateReport 生成 Markdown 报告
func handleGenerateReport(c *gin.Context) {
	var req struct {
		Date string `json:"date"`
	}
	c.ShouldBindJSON(&req)

	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	}

	// 复用 MCP 的报告生成逻辑（通过直接调用）
	// 这里简化实现，生成基础报告
	report := generateMarkdownReport(req.Date)

	c.JSON(http.StatusOK, gin.H{
		"markdown":  report,
		"date":      req.Date,
		"timestamp": time.Now().UnixMilli(),
	})
}

// generateMarkdownReport 生成 Markdown 报告
func generateMarkdownReport(dateStr string) string {
	cpuTotal := windows.GetCPUTotalPercent()
	cpuCores := windows.GetCPUCoreCount()
	_, _, _, memPercent := windows.GetMemoryInfo()
	disks := windows.GetAllDisks()

	var sb strings.Builder
	sb.WriteString("# 边缘监控平台 - 智能诊断报告\n\n")
	sb.WriteString(fmt.Sprintf("**生成时间**: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**报告日期**: %s\n\n", dateStr))
	sb.WriteString("---\n\n")

	sb.WriteString("## 核心指标\n\n")
	sb.WriteString("| 指标 | 数值 |\n|------|------|\n")
	sb.WriteString(fmt.Sprintf("| CPU 使用率 | %.1f%% |\n", cpuTotal))
	sb.WriteString(fmt.Sprintf("| CPU 核心数 | %d |\n", cpuCores))
	sb.WriteString(fmt.Sprintf("| 内存使用率 | %.1f%% |\n", memPercent))

	// Trace 统计
	var totalTraces, completedTraces, errorTraces int
	todayDB := storage.GetTodayDB()
	if todayDB != nil {
		todayDB.QueryRow(`SELECT COUNT(*) FROM traces`).Scan(&totalTraces)
		todayDB.QueryRow(`SELECT COUNT(*) FROM traces WHERE status='completed'`).Scan(&completedTraces)
		todayDB.QueryRow(`SELECT COUNT(*) FROM traces WHERE status='error'`).Scan(&errorTraces)
	}
	sb.WriteString(fmt.Sprintf("| 总请求数 | %d |\n", totalTraces))
	sb.WriteString(fmt.Sprintf("| 错误请求 | %d |\n", errorTraces))
	if totalTraces > 0 {
		sb.WriteString(fmt.Sprintf("| 成功率 | %.2f%% |\n", float64(completedTraces)/float64(totalTraces)*100))
	}
	sb.WriteString("\n")

	// 磁盘
	sb.WriteString("## 磁盘状态\n\n")
	sb.WriteString("| 挂载点 | 总容量(GB) | 可用(GB) | 可用比例 |\n|--------|-----------|---------|----------|\n")
	for _, d := range disks {
		sb.WriteString(fmt.Sprintf("| %s | %.1f | %.1f | %.1f%% |\n", d.Mount, d.TotalGB, d.FreeGB, d.FreePercent))
	}
	sb.WriteString("\n")

	// 进程
	sb.WriteString("## 进程状态\n\n")
	sb.WriteString("| 进程名 | 状态 | CPU% | 内存(MB) |\n|--------|------|------|---------||\n")
	for _, name := range []string{"CXJPos.exe", "CXJBackend.exe"} {
		stats := windows.GetProcessStats(name)
		status := "Running"
		if !stats.Exists {
			status = "Stopped"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %.1f | %.1f |\n", name, status, stats.CPUPercent, stats.MemoryMB))
	}
	sb.WriteString("\n---\n\n")
	sb.WriteString(fmt.Sprintf("*报告由 Chimera Monitor 自动生成 - %s*\n", time.Now().Format("2006-01-02 15:04:05")))

	return sb.String()
}
