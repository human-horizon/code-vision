//go:build webview
// +build webview

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/human-horizon/code-vision/pkg/vision"

	"github.com/webview/webview"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	log.Printf("Loading project: %s", path)

	// Start API server
	go startServer(port, path)

	// Wait for server
	fmt.Printf("Server starting on http://localhost:%s\n", port)

	// Create WebView window
	w := webview.NewWindow(true)
	defer w.Destroy()

	w.SetTitle("Vision - Code Visualization")
	w.SetSize(1400, 900, webview.HintNone)

	url := fmt.Sprintf("http://localhost:%s", port)
	w.Navigate(url)

	if err := w.Run(); err != nil {
		log.Fatal(err)
	}
}

func startServer(port, path string) {
	mux := http.NewServeMux()

	// Determine web directory
	webDir := "./web"
	if execDir := filepath.Dir(os.Args[0]); execDir != "." {
		testDir := filepath.Join(execDir, "web")
		if _, err := os.Stat(testDir); err == nil {
			webDir = testDir
		}
	}
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	// API: Get project info
	mux.HandleFunc("GET /api/project", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		project, err := vision.Analyze(path, nil)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		json.NewEncoder(w).Encode(project)
	})

	// API: Get file tree
	mux.HandleFunc("GET /api/tree", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		project, err := vision.Analyze(path, nil)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		tree := vision.GetTree(project)
		json.NewEncoder(w).Encode(tree)
	})

	// API: Get metrics
	mux.HandleFunc("GET /api/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		project, err := vision.Analyze(path, nil)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		metrics := vision.GetMetrics(project)
		json.NewEncoder(w).Encode(metrics)
	})

	// API: Get graph
	mux.HandleFunc("GET /api/graph", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		project, err := vision.Analyze(path, nil)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		graph, err := vision.BuildGraph(project)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		json.NewEncoder(w).Encode(graph)
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("API server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
