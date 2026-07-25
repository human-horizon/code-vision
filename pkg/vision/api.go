package vision

import (
	"encoding/json"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/human-horizon/code-vision/internal/core/model"
)

func (s *Server) handleAPIProject(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"name":      s.project.Name,
		"root":      s.project.Root,
		"languages": s.project.Meta.Languages,
		"metrics": map[string]any{
			"totalFiles":   s.project.Meta.TotalFiles,
			"totalLOC":     s.project.Meta.TotalLOC,
			"totalModules": len(s.project.Modules),
			"mainLanguage": s.project.Meta.MainLanguage,
		},
	})
}

func (s *Server) handleAPIFiles(w http.ResponseWriter, r *http.Request) {
	prefix := strings.TrimPrefix(r.URL.Path, "/api/files")
	prefix = strings.TrimPrefix(prefix, "/")

	files := make([]map[string]any, 0)
	for _, file := range s.project.Files {
		rel, err := filepath.Rel(s.project.Root, file.Path)
		if err != nil {
			continue
		}
		if prefix != "" && !(rel == prefix || strings.HasPrefix(rel, prefix+"/")) {
			continue
		}
		if prefix != "" {
			suffix, _ := filepath.Rel(prefix, rel)
			if suffix == "." || strings.Contains(suffix, "..") {
				continue
			}
			if strings.Contains(suffix, string(filepath.Separator)) {
				continue
			}
		}
		files = append(files, fileSummary(&file, rel))
	}

	writeJSON(w, map[string]any{"files": files, "path": prefix})
}

func (s *Server) handleAPIFile(w http.ResponseWriter, r *http.Request) {
	relPath := strings.TrimPrefix(r.URL.Path, "/api/file/")
	relPath = filepath.FromSlash(relPath)

	absPath := filepath.Join(s.project.Root, relPath)
	for _, file := range s.project.Files {
		if file.Path != absPath {
			continue
		}
		rel, _ := filepath.Rel(s.project.Root, file.Path)
		writeJSON(w, map[string]any{
			"path":    rel,
			"name":    filepath.Base(rel),
			"lang":    file.Lang,
			"size":    file.Size,
			"loc":     file.LOC,
			"metrics": file.Metrics,
			"exports": file.Exports,
			"imports": file.Imports,
		})
		return
	}
	http.NotFound(w, r)
}

func (s *Server) handleAPISource(w http.ResponseWriter, r *http.Request) {
	relPath := strings.TrimPrefix(r.URL.Path, "/api/source/")
	relPath = filepath.FromSlash(relPath)

	absPath := filepath.Join(s.project.Root, relPath)
	data, err := os.ReadFile(absPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(data)
}

func (s *Server) handleAPISymbol(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/symbol/"), "/")
	if len(parts) < 2 {
		http.Error(w, "invalid symbol path", http.StatusBadRequest)
		return
	}
	name := parts[len(parts)-1]
	relPath := filepath.FromSlash(strings.Join(parts[:len(parts)-1], "/"))
	absPath := filepath.Join(s.project.Root, relPath)

	for _, file := range s.project.Files {
		if file.Path != absPath {
			continue
		}
		for _, exp := range file.Exports {
			if exp.Name != name {
				continue
			}
			writeJSON(w, map[string]any{
				"path":            relPath,
				"name":            exp.Name,
				"kind":            exp.Kind,
				"line":            exp.Line,
				"startLine":       exp.StartLine,
				"endLine":         exp.EndLine,
				"signature":       exp.Signature,
				"parsedSignature": exp.ParsedSignature,
				"doc":             exp.Doc,
				"source":          exp.Source,
				"sourceHTML":      highlightCodeBlock(exp.Source, string(file.Lang)),
			})
			return
		}
	}
	http.NotFound(w, r)
}

func fileSummary(file *model.File, relPath string) map[string]any {
	return map[string]any{
		"path":        relPath,
		"name":        filepath.Base(relPath),
		"lang":        file.Lang,
		"size":        file.Size,
		"loc":         file.LOC,
		"complexity":  file.Metrics.Complexity,
		"exportCount": len(file.Exports),
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func (s *Server) handleAPIGraph(w http.ResponseWriter, r *http.Request) {
	graph, err := BuildGraph(s.project)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	nodes := make([]map[string]any, 0, len(graph.Nodes))
	for _, node := range graph.Nodes {
		nodes = append(nodes, map[string]any{
			"id":    node.ID,
			"label": node.Label,
			"type":  node.Type,
		})
	}

	edges := make([]map[string]any, 0, len(graph.Edges))
	for _, edge := range graph.Edges {
		edges = append(edges, map[string]any{
			"from":  edge.From,
			"to":    edge.To,
			"kind":  edge.Kind,
			"label": edge.Label,
		})
	}

	writeJSON(w, map[string]any{"nodes": nodes, "edges": edges})
}

func (s *Server) handleAPIMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := GetMetrics(s.project)
	if metrics == nil {
		writeJSON(w, map[string]any{})
		return
	}

	writeJSON(w, map[string]any{
		"totalFiles":    metrics.TotalFiles,
		"totalLOC":      metrics.TotalLOC,
		"totalImports":  metrics.TotalImports,
		"maxDepth":      metrics.MaxDepth,
		"cyclomaticAvg": metrics.CyclomaticAvg,
		"hotspots":      metrics.Hotspots,
	})
}

type treeNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"isDir"`
	Children []treeNode `json:"children,omitempty"`
}

func (s *Server) handleAPITree(w http.ResponseWriter, r *http.Request) {
	root := treeNode{Name: s.project.Name, Path: ".", IsDir: true, Children: []treeNode{}}

	for _, file := range s.project.Files {
		rel, err := filepath.Rel(s.project.Root, file.Path)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		insertFile(&root, parts)
	}

	writeJSON(w, root)
}

func insertFile(root *treeNode, parts []string) {
	current := root
	for i, part := range parts {
		if part == "" {
			continue
		}
		isLast := i == len(parts)-1
		found := false
		for j := range current.Children {
			if current.Children[j].Name == part {
				current = &current.Children[j]
				found = true
				break
			}
		}
		if !found {
			path := strings.Join(parts[:i+1], "/")
			newNode := treeNode{Name: part, Path: path, IsDir: !isLast, Children: []treeNode{}}
			current.Children = append(current.Children, newNode)
			current = &current.Children[len(current.Children)-1]
		}
	}
}

func (s *Server) handleAPIWatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	absPath, err := filepath.Abs(payload.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	info, err := os.Stat(absPath)
	if err != nil || !info.IsDir() {
		http.Error(w, "not a directory", http.StatusBadRequest)
		return
	}

	s.watcher.Close()
	newWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.watcher = newWatcher
	s.root = absPath

	go s.watchLoop(DefaultOptions())
	if err := s.watchDirs(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.generate(DefaultOptions()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.broadcast("reload")
	writeJSON(w, map[string]any{"status": "ok", "root": absPath})
}

func (s *Server) handleAPIGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	outDir := payload.Path
	if outDir == "" {
		outDir = filepath.Join(s.root, "code-vision")
	}

	absOut, err := filepath.Abs(outDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := os.MkdirAll(absOut, 0755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	opts := RenderOptions{OutDir: absOut}
	if err := GenerateReportsWithOptions(s.project, s.root, opts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{"status": "ok", "outDir": absOut})
}

func highlightCodeBlock(source, lang string) string {
	highlighted, err := highlightCode(source, chromaLang(lang))
	if err != nil {
		return "<pre><code>" + html.EscapeString(source) + "</code></pre>"
	}
	return highlighted
}
