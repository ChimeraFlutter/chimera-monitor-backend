package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	mu          sync.RWMutex
	todayDB     *sql.DB
	mainDB      *sql.DB
	currentDate string
	storeID     string
	posCode     string
)

// Initialize 初始化存储
func Initialize(dataDir string) error {
	// 创建目录结构
	dirs := []string{
		filepath.Join(dataDir, "logs"),
		filepath.Join(dataDir, "dbs"),
	}
	
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}
	
	// 初始化日志写入器
	if err := InitLogWriter(filepath.Join(dataDir, "logs")); err != nil {
		return fmt.Errorf("failed to init log writer: %w", err)
	}
	
	// 初始化数据库
	if err := initDatabases(filepath.Join(dataDir, "dbs")); err != nil {
		return fmt.Errorf("failed to init databases: %w", err)
	}
	
	return nil
}

// SetConfig 设置配置信息
func SetConfig(sid, pc string) {
	storeID = sid
	posCode = pc
}

// initDatabases 初始化数据库（main.db + 当天库）
func initDatabases(dbDir string) error {
	var err error
	
	// 1. 初始化 main.db（永久库，存储聚合数据）
	mainDBPath := filepath.Join(dbDir, "main.db")
	mainDB, err = sql.Open("sqlite", mainDBPath)
	if err != nil {
		return fmt.Errorf("failed to open main.db: %w", err)
	}
	
	// 创建 main.db 表结构
	if err := createMainDBTables(mainDB); err != nil {
		return fmt.Errorf("failed to create main.db tables: %w", err)
	}
	
	// 2. 切换到当天数据库
	if err := switchToTodayDB(dbDir); err != nil {
		return fmt.Errorf("failed to switch to today's DB: %w", err)
	}
	
	// 3. 启动定时任务（每天 23:59 切换数据库）
	go dailyDatabaseRotation(dbDir)
	
	return nil
}

// createMainDBTables 创建 main.db 表结构
func createMainDBTables(db *sql.DB) error {
	schemas := []string{
		// 业务小时聚合表
		`CREATE TABLE IF NOT EXISTS business_hourly (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			hour TEXT NOT NULL,  -- YYYY-MM-DD HH:00
			trace_type TEXT NOT NULL,
			total_count INTEGER DEFAULT 0,
			success_count INTEGER DEFAULT 0,
			error_count INTEGER DEFAULT 0,
			avg_duration INTEGER DEFAULT 0,
			min_duration INTEGER DEFAULT 0,
			max_duration INTEGER DEFAULT 0,
			created_at INTEGER NOT NULL,
			UNIQUE(hour, trace_type)
		)`,
		
		// 每日统计表
		`CREATE TABLE IF NOT EXISTS daily_summary (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date TEXT NOT NULL UNIQUE,  -- YYYY-MM-DD
			total_traces INTEGER DEFAULT 0,
			total_spans INTEGER DEFAULT 0,
			total_network_requests INTEGER DEFAULT 0,
			avg_response_time INTEGER DEFAULT 0,
			error_rate REAL DEFAULT 0,
			health_score REAL DEFAULT 0,
			avg_cpu REAL,
			max_cpu REAL,
			avg_memory REAL,
			max_memory REAL,
			avg_gateway_latency REAL,
			network_loss_rate REAL,
			network_quality_score REAL,
			open_table_count INTEGER DEFAULT 0,
			open_table_avg_duration INTEGER DEFAULT 0,
			warning_count INTEGER DEFAULT 0,
			error_count INTEGER DEFAULT 0,
			critical_count INTEGER DEFAULT 0,
			created_at INTEGER NOT NULL
		)`,
		
		// 磁盘历史趋势表
		`CREATE TABLE IF NOT EXISTS disk_daily (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date TEXT NOT NULL,
			disk_name TEXT NOT NULL,
			avg_free_percent REAL,
			min_free_percent REAL,
			max_free_percent REAL,
			created_at INTEGER NOT NULL,
			UNIQUE(date, disk_name)
		)`,
		
		// 告警记录表
		`CREATE TABLE IF NOT EXISTS alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp INTEGER NOT NULL,
			level TEXT NOT NULL,  -- warning/error/critical
			type TEXT NOT NULL,   -- disk/memory/network/process
			message TEXT NOT NULL,
			value REAL,
			threshold REAL,
			resolved INTEGER DEFAULT 0,
			resolved_at INTEGER,
			created_at INTEGER NOT NULL
		)`,
		
		// 网络诊断记录表
		`CREATE TABLE IF NOT EXISTS network_diagnosis (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp INTEGER NOT NULL,
			gateway TEXT,
			gateway_status TEXT,
			dns_status TEXT,
			internet_status TEXT,
			traceroute_target TEXT,
			fail_hop INTEGER,
			problem_type TEXT,
			detail TEXT,
			created_at INTEGER NOT NULL
		)`,
	}
	
	for _, schema := range schemas {
		if _, err := db.Exec(schema); err != nil {
			return err
		}
	}
	
	return nil
}

// createTodayDBTables 创建当天库表结构
func createTodayDBTables(db *sql.DB) error {
	schemas := []string{
		// Trace 表
		`CREATE TABLE IF NOT EXISTS traces (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			trace_id TEXT NOT NULL UNIQUE,
			trace_type TEXT NOT NULL,
			start_time INTEGER NOT NULL,
			end_time INTEGER,
			status TEXT NOT NULL DEFAULT 'running',
			duration INTEGER,
			metadata TEXT,
			created_at INTEGER NOT NULL
		)`,
		
		// Span 表
		`CREATE TABLE IF NOT EXISTS spans (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			span_id TEXT NOT NULL UNIQUE,
			trace_id TEXT NOT NULL,
			span_name TEXT NOT NULL,
			parent_span_id TEXT,
			start_time INTEGER NOT NULL,
			end_time INTEGER,
			status TEXT NOT NULL DEFAULT 'running',
			duration INTEGER,
			created_at INTEGER NOT NULL
		)`,
		
		// 网络请求记录表
		`CREATE TABLE IF NOT EXISTS network_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			call_id TEXT NOT NULL UNIQUE,
			url TEXT NOT NULL,
			method TEXT NOT NULL,
			start_time INTEGER NOT NULL,
			end_time INTEGER NOT NULL,
			duration INTEGER NOT NULL,
			status_code INTEGER,
			error_message TEXT,
			created_at INTEGER NOT NULL
		)`,
		
		// 实时指标表（5 分钟保留）- CPU/内存/网络每秒采集
		`CREATE TABLE IF NOT EXISTS metrics_live (
			timestamp INTEGER PRIMARY KEY,
			cpu_total REAL,
			memory_percent REAL,
			created_at INTEGER NOT NULL
		)`,
		
		// 实时网络表（5 分钟保留）- 每秒 Ping
		`CREATE TABLE IF NOT EXISTS network_live (
			timestamp INTEGER PRIMARY KEY,
			gateway_latency INTEGER,
			dns_latency INTEGER,
			internet_latency INTEGER,
			created_at INTEGER NOT NULL
		)`,
		
		// 进程实时表（5 分钟保留）- 每 5 秒采集
		`CREATE TABLE IF NOT EXISTS process_live (
			timestamp INTEGER PRIMARY KEY,
			process_name TEXT NOT NULL,
			pid INTEGER,
			cpu_percent REAL,
			memory_mb REAL,
			thread_count INTEGER,
			created_at INTEGER NOT NULL
		)`,
		
		// 系统指标分钟表 - 每分钟聚合统计
		`CREATE TABLE IF NOT EXISTS metrics_realtime (
			timestamp INTEGER PRIMARY KEY,
			cpu_total REAL,
			memory_percent REAL,
			gateway_latency INTEGER,
			gateway_success_rate REAL,
			gateway_jitter REAL,
			dns_latency INTEGER,
			internet_latency INTEGER,
			created_at INTEGER NOT NULL
		)`,
		
		// 磁盘快照表 - 启动时 + 每小时采集
		`CREATE TABLE IF NOT EXISTS disk_snapshot (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp INTEGER NOT NULL,
			mount TEXT NOT NULL,
			total_gb REAL,
			free_gb REAL,
			free_percent REAL,
			warning TEXT,
			created_at INTEGER NOT NULL
		)`,
		
		// 进程指标表 - 每分钟统计
		`CREATE TABLE IF NOT EXISTS process_metrics (
			timestamp INTEGER,
			process_name TEXT,
			running INTEGER,
			cpu_percent REAL,
			memory_mb REAL,
			threads INTEGER,
			uptime_sec INTEGER,
			created_at INTEGER NOT NULL,
			PRIMARY KEY (timestamp, process_name)
		)`,
		
		// 创建索引
		`CREATE INDEX IF NOT EXISTS idx_traces_trace_id ON traces(trace_id)`,
		`CREATE INDEX IF NOT EXISTS idx_spans_trace_id ON spans(trace_id)`,
		`CREATE INDEX IF NOT EXISTS idx_network_call_id ON network_records(call_id)`,
		`CREATE INDEX IF NOT EXISTS idx_network_time ON network_records(start_time, end_time)`,
		`CREATE INDEX IF NOT EXISTS idx_disk_snapshot_time ON disk_snapshot(timestamp)`,
	}
	
	for _, schema := range schemas {
		if _, err := db.Exec(schema); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}
	
	return nil
}

// switchToTodayDB 切换到当天的数据库
func switchToTodayDB(dbDir string) error {
	mu.Lock()
	defer mu.Unlock()
	
	today := time.Now().Format("20060102")
	
	// 如果已经是当天的数据库，不需要切换
	if today == currentDate && todayDB != nil {
		return nil
	}
	
	// 关闭旧数据库
	if todayDB != nil {
		todayDB.Close()
	}
	
	// 创建新数据库
	dbPath := filepath.Join(dbDir, fmt.Sprintf("monitor_%s.db", today))
	var err error
	todayDB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", dbPath, err)
	}
	
	// 创建表结构
	if err := createTodayDBTables(todayDB); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}
	
	currentDate = today
	fmt.Printf("[Database] Switched to %s\n", dbPath)
	
	return nil
}

// GetTodayDB 获取当天数据库连接
func GetTodayDB() *sql.DB {
	mu.RLock()
	defer mu.RUnlock()
	return todayDB
}

// GetMainDB 获取主数据库连接
func GetMainDB() *sql.DB {
	return mainDB
}

// dailyDatabaseRotation 每天 23:59 切换数据库
func dailyDatabaseRotation(dbDir string) {
	for {
		now := time.Now()
		
		// 计算到明天 00:00 的持续时间
		tomorrow := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(24 * time.Hour)
		duration := tomorrow.Sub(now)
		
		// 在 23:59 切换（提前 1 分钟）
		time.Sleep(duration - 1*time.Minute)
		
		// 执行聚合任务（将当天数据聚合到 main.db）
		if err := aggregateDailyData(); err != nil {
			fmt.Printf("[Database] Daily aggregation failed: %v\n", err)
		}
		
		// 切换到新数据库
		if err := switchToTodayDB(dbDir); err != nil {
			fmt.Printf("[Database] Database rotation failed: %v\n", err)
		}
		
		// 清理 7 天前的旧数据库
		if err := cleanupOldDatabases(dbDir, 7); err != nil {
			fmt.Printf("[Database] Cleanup failed: %v\n", err)
		}
	}
}

// aggregateDailyData 聚合当天数据到 main.db
func aggregateDailyData() error {
	fmt.Println("[Database] Running daily aggregation...")
	
	todayDB := GetTodayDB()
	if todayDB == nil {
		return fmt.Errorf("today DB is nil")
	}
	
	// TODO: 实现聚合逻辑
	// 1. 统计当天的 traces/spans/network_records
	// 2. 计算平均响应时间、错误率、健康分数
	// 3. 插入到 main.db 的 daily_summary 表
	
	return nil
}

// cleanupOldDatabases 清理 N 天前的数据库
func cleanupOldDatabases(dbDir string, days int) error {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	
	files, err := filepath.Glob(filepath.Join(dbDir, "monitor_*.db"))
	if err != nil {
		return err
	}
	
	for _, file := range files {
		// 从文件名提取日期
		baseName := filepath.Base(file)
		dateStr := baseName[8:16]  // monitor_YYYYMMDD.db
		
		fileDate, err := time.Parse("20060102", dateStr)
		if err != nil {
			continue
		}
		
		if fileDate.Before(cutoffDate) {
			if err := os.Remove(file); err != nil {
				fmt.Printf("[Database] Failed to delete %s: %v\n", file, err)
			} else {
				fmt.Printf("[Database] Deleted old database: %s\n", file)
			}
		}
	}
	
	return nil
}

// Close 关闭所有数据库连接
func Close() {
	mu.Lock()
	defer mu.Unlock()
	
	if todayDB != nil {
		todayDB.Close()
		todayDB = nil
	}
	
	if mainDB != nil {
		mainDB.Close()
		mainDB = nil
	}
	
	fmt.Println("[Database] All connections closed")
}
