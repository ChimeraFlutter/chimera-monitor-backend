package storage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogWriter 日志写入器（JSON Lines 格式，带双层缓冲）
type BufferedLogWriter struct {
	mu       sync.Mutex
	buffer   map[string]*bufio.Writer  // 按日志类型分离缓冲区
	files    map[string]*os.File       // 按日志类型分离文件
	dataDir  string
	flushing bool
}

var LogWriter *BufferedLogWriter

// InitLogWriter 初始化日志写入器
func InitLogWriter(dataDir string) error {
	LogWriter = &BufferedLogWriter{
		buffer:  make(map[string]*bufio.Writer),
		files:   make(map[string]*os.File),
		dataDir: dataDir,
	}
	
	// 启动定时刷新协程（500ms）
	go LogWriter.autoFlush()
	
	return nil
}

// Write 写入日志（线程安全）
func (w *BufferedLogWriter) Write(logType string, data map[string]interface{}) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	// 获取或创建文件
	file, ok := w.files[logType]
	if !ok {
		var err error
		filePath := filepath.Join(w.dataDir, fmt.Sprintf("%s_%s.jsonl", logType, time.Now().Format("20060102")))
		file, err = os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Printf("[LogWriter] Failed to create log file: %v\n", err)
			return
		}
		w.files[logType] = file
		w.buffer[logType] = bufio.NewWriter(file)
	}
	
	// 添加时间戳
	data["written_at"] = time.Now().UnixMilli()
	
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		fmt.Printf("[LogWriter] Failed to marshal JSON: %v\n", err)
		return
	}
	
	// 写入缓冲区
	writer := w.buffer[logType]
	if _, err := writer.Write(jsonData); err != nil {
		fmt.Printf("[LogWriter] Failed to write to buffer: %v\n", err)
		return
	}
	if _, err := writer.WriteString("\n"); err != nil {
		fmt.Printf("[LogWriter] Failed to write newline: %v\n", err)
		return
	}
}

// Flush 强制刷新所有缓冲区到磁盘
func (w *BufferedLogWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	for logType, writer := range w.buffer {
		if err := writer.Flush(); err != nil {
			fmt.Printf("[LogWriter] Failed to flush %s: %v\n", logType, err)
		}
	}
}

// autoFlush 定时刷新（500ms）
func (w *BufferedLogWriter) autoFlush() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	
	for range ticker.C {
		w.Flush()
	}
}

// Close 关闭所有文件
func (w *BufferedLogWriter) Close() {
	w.Flush()
	
	w.mu.Lock()
	defer w.mu.Unlock()
	
	for logType, file := range w.files {
		if file != nil {
			file.Close()
			delete(w.files, logType)
			delete(w.buffer, logType)
		}
	}
}
