package core

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketManager 管理 WebSocket 连接
type WebSocketManager struct {
	clients map[*websocket.Conn]bool
	mu      sync.RWMutex
}

// NewWebSocketManager 创建 WebSocket 管理器
func NewWebSocketManager() *WebSocketManager {
	return &WebSocketManager{
		clients: make(map[*websocket.Conn]bool),
	}
}

// AddClient 添加客户端连接
func (wm *WebSocketManager) AddClient(conn *websocket.Conn) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	wm.clients[conn] = true
}

// RemoveClient 移除客户端连接
func (wm *WebSocketManager) RemoveClient(conn *websocket.Conn) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	delete(wm.clients, conn)
	conn.Close()
}

// BroadcastMetrics 广播系统指标（每秒）
func (wm *WebSocketManager) BroadcastMetrics(cpu, memory float64, gateway, dns, internet int) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	msg := map[string]interface{}{
		"type": "metrics",
		"data": map[string]interface{}{
			"cpu":       cpu,
			"memory":    memory,
			"gateway":   gateway,
			"dns":       dns,
			"internet":  internet,
			"timestamp": time.Now().UnixMilli(),
		},
	}

	for client := range wm.clients {
		client.WriteJSON(msg)
	}
}

// BroadcastProcess 广播进程指标（每 5 秒）
func (wm *WebSocketManager) BroadcastProcess(name string, cpu float64, memory float64) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	msg := map[string]interface{}{
		"type": "process",
		"data": map[string]interface{}{
			"name":      name,
			"cpu":       cpu,
			"memory":    memory,
			"timestamp": time.Now().UnixMilli(),
		},
	}

	for client := range wm.clients {
		client.WriteJSON(msg)
	}
}

// BroadcastAlert 广播告警（实时）
func (wm *WebSocketManager) BroadcastAlert(alert Alert) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	msg := map[string]interface{}{
		"type": "alert",
		"data": alert,
	}

	for client := range wm.clients {
		client.WriteJSON(msg)
	}
}

// GetClientCount 获取客户端数量
func (wm *WebSocketManager) GetClientCount() int {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	return len(wm.clients)
}
