package vision

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/human-horizon/code-vision/internal/core/model"
)

type Server struct {
	root     string
	port     int
	open     bool
	analysis *Options

	project *model.Project
	files   map[string][]byte
	filesMu sync.RWMutex

	staticDir string
	apiOnly   bool

	watcher   *fsnotify.Watcher
	clients   map[chan string]struct{}
	clientsMu sync.RWMutex
	debounce  *time.Timer
	debMu     sync.Mutex
}

type ServerOptions struct {
	Port      int
	Open      bool
	Analysis  *Options
	StaticDir string
	APIOnly   bool
}

func NewServer(root string, opts ServerOptions) *Server {
	return &Server{
		root:      root,
		port:      opts.Port,
		open:      opts.Open,
		analysis:  opts.Analysis,
		staticDir: opts.StaticDir,
		apiOnly:   opts.APIOnly,
		files:     make(map[string][]byte),
		clients:   make(map[chan string]struct{}),
	}
}

func Serve(root string, opts ServerOptions) error {
	return NewServer(root, opts).Start()
}

func (s *Server) Start() error {
	absPath, err := filepath.Abs(s.root)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}
	s.root = absPath

	info, err := os.Stat(s.root)
	if err != nil {
		return fmt.Errorf("stat path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path must be a directory")
	}

	analysisOpts := s.analysis
	if analysisOpts == nil {
		analysisOpts = DefaultOptions()
	}

	fmt.Println("🔍 Running initial analysis...")
	if err := s.generate(analysisOpts); err != nil {
		return fmt.Errorf("initial generation: %w", err)
	}
	fmt.Println("✅ Analysis ready")
	fmt.Println()

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	s.watcher = watcher
	defer watcher.Close()

	if err := s.watchDirs(); err != nil {
		return fmt.Errorf("watch dirs: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/project", s.handleAPIProject)
	mux.HandleFunc("/api/files", s.handleAPIFiles)
	mux.HandleFunc("/api/files/", s.handleAPIFiles)
	mux.HandleFunc("/api/file/", s.handleAPIFile)
	mux.HandleFunc("/api/source/", s.handleAPISource)
	mux.HandleFunc("/api/symbol/", s.handleAPISymbol)
	mux.HandleFunc("/api/tree", s.handleAPITree)
	mux.HandleFunc("/api/graph", s.handleAPIGraph)
	mux.HandleFunc("/api/metrics", s.handleAPIMetrics)
	mux.HandleFunc("/api/generate", s.handleAPIGenerate)
	mux.HandleFunc("/events", s.handleEvents)
	mux.HandleFunc("/src/", s.handleSource)
	mux.HandleFunc("/api/watch", s.handleAPIWatch)

	if s.apiOnly {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "API only", http.StatusNotFound)
		})
	} else if s.staticDir != "" {
		fs := http.FileServer(http.Dir(s.staticDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				if _, err := os.Stat(filepath.Join(s.staticDir, r.URL.Path)); os.IsNotExist(err) {
					r.URL.Path = "/"
				}
			}
			fs.ServeHTTP(w, r)
		})
	} else {
		mux.HandleFunc("/", s.handlePage)
	}

	go s.watchLoop(analysisOpts)

	addr := fmt.Sprintf(":%d", s.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	url := fmt.Sprintf("http://localhost:%d", listener.Addr().(*net.TCPAddr).Port)
	fmt.Printf("🌐 Serving at %s\n", url)
	fmt.Println("👀 Watching for changes... (Ctrl+C to stop)")
	fmt.Println()

	if s.open {
		s.openBrowser(url)
	}

	var handler http.Handler = mux
	if s.apiOnly {
		handler = corsMiddleware(mux)
	}

	return http.Serve(listener, handler)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) generate(analysisOpts *Options) error {
	project, err := Analyze(s.root, analysisOpts)
	if err != nil {
		return err
	}

	s.project = project

	sourceLinkFn := func(relPath string) string {
		return "/src/" + filepath.ToSlash(relPath)
	}

	pages, err := BuildHTMLReports(project, sourceLinkFn)
	if err != nil {
		return err
	}

	s.filesMu.Lock()
	s.files = pages
	s.filesMu.Unlock()
	return nil
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}

	s.filesMu.RLock()
	data, ok := s.files[path]
	s.filesMu.RUnlock()

	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func (s *Server) handleSource(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/src/")
	if rel == "" || strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}

	absRoot, err := filepath.Abs(s.root)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	path := filepath.Join(absRoot, filepath.FromSlash(rel))
	absPath, err := filepath.Abs(path)
	if err != nil || !strings.HasPrefix(absPath, absRoot+string(filepath.Separator)) && absPath != absRoot {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, absPath)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	ch := make(chan string, 4)
	s.addClient(ch)
	defer s.removeClient(ch)

	fmt.Fprint(w, "data: connected\n\n")
	flusher.Flush()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func (s *Server) addClient(ch chan string) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	s.clients[ch] = struct{}{}
}

func (s *Server) removeClient(ch chan string) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	delete(s.clients, ch)
	close(ch)
}

func (s *Server) broadcast(msg string) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	for ch := range s.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (s *Server) watchDirs() error {
	return filepath.Walk(s.root, func(p string, fi os.FileInfo, err error) error {
		if err != nil || !fi.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(s.root, p)
		if shouldSkipDir(rel) {
			return filepath.SkipDir
		}
		return s.watcher.Add(p)
	})
}

func (s *Server) watchLoop(analysisOpts *Options) {
	for {
		select {
		case event, ok := <-s.watcher.Events:
			if !ok {
				return
			}
			rel, _ := filepath.Rel(s.root, event.Name)
			relSlash := filepath.ToSlash(rel)
			if shouldSkipDir(relSlash) {
				continue
			}
			if event.Op&fsnotify.Create == fsnotify.Create {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					if !shouldSkipDir(relSlash) {
						_ = s.watcher.Add(event.Name)
					}
				}
			}
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename|fsnotify.Chmod) == 0 {
				continue
			}
			s.debMu.Lock()
			if s.debounce != nil {
				s.debounce.Stop()
			}
			s.debounce = time.AfterFunc(500*time.Millisecond, func() {
				fmt.Printf("🔄 Change detected: %s\n", relSlash)
				if err := s.generate(analysisOpts); err != nil {
					log.Printf("⚠️ Regeneration error: %v", err)
					return
				}
				fmt.Println("✅ Reports updated")
				s.broadcast("reload")
			})
			s.debMu.Unlock()
		case err, ok := <-s.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watch error: %v", err)
		}
	}
}

func (s *Server) openBrowser(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}
	_ = exec.Command(cmd, args...).Start()
}

func shouldSkipDir(name string) bool {
	slash := filepath.ToSlash(name)
	skip := []string{
		".git", "node_modules", "vendor", ".venv",
		"__pycache__", ".idea", ".vscode", ".opencode",
		"target", "bin", "dist", "build",
	}
	for _, item := range skip {
		if slash == item || strings.HasPrefix(slash, item+"/") {
			return true
		}
	}
	if strings.HasPrefix(filepath.Base(slash), ".") && slash != "." {
		return true
	}
	return false
}
