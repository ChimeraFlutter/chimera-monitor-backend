package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"chimera-monitor-backend/core"
	"chimera-monitor-backend/http"
	"chimera-monitor-backend/mcp"
	"chimera-monitor-backend/storage"
)

var (
	httpPort    = flag.Int("http-port", 32230, "HTTP server port")
	mcpPort     = flag.Int("mcp-port", 32231, "MCP server port")
	dataDir     = flag.String("data-dir", "", "Data directory path")
	apiKey      = flag.String("api-key", "", "MCP API Key for authentication")
	standalone  = flag.Bool("standalone", false, "Run in standalone mode (not FFI)")
)

func main() {
	flag.Parse()

	if *dataDir == "" {
		fmt.Println("Error: -data-dir is required")
		os.Exit(1)
	}

	fmt.Printf("🚀 Chimera Monitor Backend Starting...\n")
	fmt.Printf("   HTTP Port: %d\n", *httpPort)
	fmt.Printf("   MCP Port: %d\n", *mcpPort)
	fmt.Printf("   Data Dir: %s\n", *dataDir)
	fmt.Printf("   Mode: %s\n", map[bool]string{true: "Standalone", false: "FFI"}[*standalone])

	// Initialize storage
	if err := storage.Initialize(*dataDir); err != nil {
		fmt.Printf("❌ Storage initialization failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Storage initialized")

	// Initialize core services
	config := core.MonitorConfig{
		StoreID:      "",
		POSCode:      "",
		POSAddress:   "",
		IsHost:       false,
		DataDir:      *dataDir,
		HTTPPort:     *httpPort,
		StandaloneMode: *standalone,
	}
	
	if err := core.Initialize(config); err != nil {
		fmt.Printf("❌ Core initialization failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Core initialized")

	// Start HTTP server
	go func() {
		if err := httpserver.StartServer(*httpPort); err != nil {
			fmt.Printf("❌ HTTP server failed: %v\n", err)
		}
	}()
	fmt.Println("✅ HTTP server started")

	// Start WebSocket server
	go func() {
		if err := httpserver.StartWebSocket(*httpPort); err != nil {
			fmt.Printf("❌ WebSocket server failed: %v\n", err)
		}
	}()
	fmt.Println("✅ WebSocket server started")

	// Start scheduler (real-time metrics collection)
	go func() {
		core.StartScheduler()
	}()
	fmt.Println("✅ Scheduler started")

	// Start MCP server if in standalone mode
	if *standalone {
		go func() {
			mcpAPIKey := *apiKey
			if mcpAPIKey == "" {
				mcpAPIKey = "chimera-monitor-default-key"
			}
			cfg := mcp.MCPConfig{
				Port:   *mcpPort,
				APIKey: mcpAPIKey,
			}
			if err := mcp.StartServer(cfg); err != nil {
				fmt.Printf("❌ MCP server failed: %v\n", err)
			}
		}()
		fmt.Println("✅ MCP server started")
	}

	fmt.Println("🎉 Chimera Monitor Backend is ready!")

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n🛑 Shutting down...")
	core.Shutdown()
	storage.Close()
	fmt.Println("✅ Shutdown complete")
}


