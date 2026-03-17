package mcp

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// MCPConfig MCP 服务器配置
type MCPConfig struct {
	Port   int
	APIKey string
}

var (
	mcpConfig MCPConfig
	mcpRouter *gin.Engine
)

// StartServer 启动 MCP Server
func StartServer(cfg MCPConfig) error {
	mcpConfig = cfg

	gin.SetMode(gin.ReleaseMode)
	mcpRouter = gin.New()
	mcpRouter.Use(gin.Recovery())
	mcpRouter.Use(corsMiddleware())
	mcpRouter.Use(apiKeyAuthMiddleware())
	mcpRouter.Use(rateLimitMiddleware(60, time.Minute)) // 60 requests/minute

	// MCP 路由
	mcpRouter.POST("/invoke", handleInvoke)
	mcpRouter.GET("/methods", handleListMethods)

	addr := fmt.Sprintf(":%d", cfg.Port)
	fmt.Printf("[MCP] Server starting on %s (API Key: %s...)\n", addr, cfg.APIKey[:8])

	return mcpRouter.Run(addr)
}

// --- JSON-RPC 2.0 结构 ---

// MCPRequest JSON-RPC 请求
type MCPRequest struct {
	Method string                 `json:"method" binding:"required"`
	Params map[string]interface{} `json:"params,omitempty"`
	ID     interface{}            `json:"id,omitempty"`
}

// MCPResponse JSON-RPC 响应
type MCPResponse struct {
	Result interface{} `json:"result,omitempty"`
	Error  *MCPError   `json:"error,omitempty"`
	ID     interface{} `json:"id,omitempty"`
}

// MCPError JSON-RPC 错误
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// --- 路由处理 ---

func handleInvoke(c *gin.Context) {
	var req MCPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, MCPResponse{
			Error: &MCPError{Code: -32600, Message: "Invalid request: " + err.Error()},
			ID:    req.ID,
		})
		return
	}

	result, err := dispatchMethod(req.Method, req.Params)
	if err != nil {
		c.JSON(http.StatusOK, MCPResponse{
			Error: &MCPError{Code: -32601, Message: err.Error()},
			ID:    req.ID,
		})
		return
	}

	c.JSON(http.StatusOK, MCPResponse{
		Result: result,
		ID:     req.ID,
	})
}

func handleListMethods(c *gin.Context) {
	methods := []map[string]interface{}{
		{
			"name":        "get_metrics",
			"description": "获取系统实时指标（CPU、内存、磁盘、网络）",
			"params":      []interface{}{},
		},
		{
			"name":        "get_process_list",
			"description": "获取监控进程列表及状态",
			"params":      []interface{}{},
		},
		{
			"name":        "get_slow_requests",
			"description": "获取慢请求 TOP 排行",
			"params": []map[string]string{
				{"name": "threshold", "type": "number", "description": "慢请求阈值（毫秒），默认 3000"},
				{"name": "limit", "type": "number", "description": "返回条数，默认 50"},
			},
		},
		{
			"name":        "get_alerts",
			"description": "获取告警列表",
			"params": []map[string]string{
				{"name": "status", "type": "string", "description": "过滤状态：active/resolved/all，默认 active"},
			},
		},
		{
			"name":        "generate_report",
			"description": "生成 Markdown 诊断报告",
			"params": []map[string]string{
				{"name": "date", "type": "string", "description": "报告日期，格式 YYYY-MM-DD，默认今天"},
			},
		},
		{
			"name":        "query_traces",
			"description": "查询链路追踪信息",
			"params": []map[string]string{
				{"name": "callId", "type": "string", "description": "调用 ID（可选）"},
				{"name": "traceType", "type": "string", "description": "追踪类型（可选）"},
				{"name": "limit", "type": "number", "description": "返回条数，默认 20"},
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"methods": methods,
		"version": "1.0.0",
	})
}

// --- 中间件 ---

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func apiKeyAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// OPTIONS 请求不验证
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			// 也支持 Authorization Bearer 方式
			auth := c.GetHeader("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				apiKey = strings.TrimPrefix(auth, "Bearer ")
			}
		}

		if apiKey != mcpConfig.APIKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, MCPResponse{
				Error: &MCPError{Code: -32000, Message: "Unauthorized: invalid API key"},
			})
			return
		}

		c.Next()
	}
}

// rateLimitMiddleware 简单的滑动窗口限流
func rateLimitMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
	type clientInfo struct {
		count    int
		resetAt  time.Time
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]*clientInfo)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		info, exists := clients[ip]
		if !exists || time.Now().After(info.resetAt) {
			info = &clientInfo{
				count:   0,
				resetAt: time.Now().Add(window),
			}
			clients[ip] = info
		}
		info.count++
		count := info.count
		mu.Unlock()

		if count > maxRequests {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, MCPResponse{
				Error: &MCPError{Code: -32000, Message: "Rate limit exceeded"},
			})
			return
		}

		c.Next()
	}
}
