package httpserver

import (
	"embed"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed dist/*
var frontendFiles embed.FS

// ServeFrontend serves the embedded frontend
func ServeFrontend(c *gin.Context) {
	w := c.Writer
	r := c.Request
	// Remove /monitor prefix if present
	path := strings.TrimPrefix(r.URL.Path, "/monitor")
	if path == "" || path == "/" {
		path = "/index.html"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// Open file from embedded FS
	file, err := frontendFiles.Open("dist" + path)
	if err != nil {
		// Try with .html extension
		if !strings.HasSuffix(path, ".html") {
			htmlPath := strings.TrimSuffix(path, "/") + ".html"
			if file2, err2 := frontendFiles.Open("dist" + htmlPath); err2 == nil {
				file = file2
				path = htmlPath
			} else {
				http.NotFound(w, r)
				return
			}
		} else {
			http.NotFound(w, r)
			return
		}
	}
	defer file.Close()

	// Get file info for size
	if stat, err := file.Stat(); err == nil {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", stat.Size()))
	}

	// Set content type
	contentType := getContentType(path)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")

	// Read and serve file
	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}
	w.Write(content)
}

func getContentType(path string) string {
	switch {
	case strings.HasSuffix(path, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(path, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(path, ".js"):
		return "application/javascript"
	case strings.HasSuffix(path, ".json"):
		return "application/json"
	case strings.HasSuffix(path, ".png"):
		return "image/png"
	case strings.HasSuffix(path, ".jpg"), strings.HasSuffix(path, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(path, ".gif"):
		return "image/gif"
	case strings.HasSuffix(path, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(path, ".ico"):
		return "image/x-icon"
	case strings.HasSuffix(path, ".woff"):
		return "font/woff"
	case strings.HasSuffix(path, ".woff2"):
		return "font/woff2"
	default:
		return "application/octet-stream"
	}
}
