package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// TreeParser builds file tree from directory
type TreeParser struct {
	registry *ParserRegistry
	exclude  []string // patterns to exclude
	root     string
}

// NewTreeParser creates a new tree parser
func NewTreeParser(registry *ParserRegistry) *TreeParser {
	return &TreeParser{
		registry: registry,
		exclude:  []string{".git", "node_modules", ".venv", "__pycache__", ".idea", ".vscode", ".opencode", "vision", "dist", "build", "target"},
	}
}

// BuildTree builds a file tree from directory path
func (tp *TreeParser) BuildTree(root string) (*model.TreeNode, error) {
	tp.root = root
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat root: %w", err)
	}

	if !info.IsDir() {
		// Single file
		file, err := tp.parseFile(root)
		if err != nil {
			return nil, err
		}
		return &model.TreeNode{
			Name:  info.Name(),
			Path:  root,
			IsDir: false,
			File:  file,
		}, nil
	}

	rootNode := &model.TreeNode{
		Name:     filepath.Base(root),
		Path:     root,
		IsDir:    true,
		Children: []*model.TreeNode{},
	}

	if err := tp.walkDir(root, rootNode); err != nil {
		return nil, err
	}

	return rootNode, nil
}

// walkDir recursively walks directory
func (tp *TreeParser) walkDir(dir string, node *model.TreeNode) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}

	var dirs []os.DirEntry
	var files []os.DirEntry

	for _, entry := range entries {
		name := entry.Name()
		entryPath := filepath.Join(dir, name)
		if tp.shouldExclude(entryPath) {
			continue
		}
		if entry.IsDir() {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}

	// Sort: directories first, then files
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].Name() < dirs[j].Name() })
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })

	// Add directories
	for _, d := range dirs {
		child := &model.TreeNode{
			Name:     d.Name(),
			Path:     filepath.Join(dir, d.Name()),
			IsDir:    true,
			Children: []*model.TreeNode{},
		}
		if err := tp.walkDir(child.Path, child); err != nil {
			// Log error but continue
			continue
		}
		node.Children = append(node.Children, child)
	}

	// Add files
	for _, f := range files {
		child, err := tp.buildFileNode(filepath.Join(dir, f.Name()), f)
		if err != nil {
			continue
		}
		node.Children = append(node.Children, child)
	}

	return nil
}

// buildFileNode creates TreeNode for a file
func (tp *TreeParser) buildFileNode(path string, entry os.DirEntry) (*model.TreeNode, error) {
	info, err := entry.Info()
	if err != nil {
		return nil, err
	}

	node := &model.TreeNode{
		Name:  entry.Name(),
		Path:  path,
		IsDir: false,
	}

	// Try to parse if we have a parser for it
	if parser, ok := tp.registry.GetForFile(path); ok {
		file, err := parser.Parse(path)
		if err == nil {
			node.File = file
		}
	}

	// Set size if we couldn't parse
	if node.File == nil {
		node.File = &model.File{
			Path: path,
			Size: info.Size(),
			Lang: detectLanguage(path),
		}
	}

	return node, nil
}

// parseFile parses a single file
func (tp *TreeParser) parseFile(path string) (*model.File, error) {
	if parser, ok := tp.registry.GetForFile(path); ok {
		return parser.Parse(path)
	}
	return nil, fmt.Errorf("no parser for %s", path)
}

// SetExclude replaces exclude patterns.
func (tp *TreeParser) SetExclude(exclude []string) {
	tp.exclude = exclude
}

// shouldExclude checks if path should be excluded.
func (tp *TreeParser) shouldExclude(path string) bool {
	name := filepath.Base(path)
	rel := name
	if tp.root != "" {
		if value, err := filepath.Rel(tp.root, path); err == nil {
			rel = filepath.ToSlash(value)
		}
	}
	for _, pattern := range tp.exclude {
		pattern = filepath.ToSlash(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}
		if name == pattern || rel == pattern || strings.HasPrefix(rel, pattern+"/") {
			return true
		}
		if strings.Contains(pattern, "*") {
			prefix := strings.TrimSuffix(pattern, "*")
			if strings.HasPrefix(name, prefix) || strings.HasPrefix(rel, prefix) {
				return true
			}
		}
	}
	return false
}

// GetFileTree returns file tree with all files
func (tp *TreeParser) GetFileTree(root string) (*model.TreeNode, error) {
	return tp.BuildTree(root)
}

// CountFiles counts total files in tree
func CountFiles(node *model.TreeNode) int {
	if node == nil {
		return 0
	}
	if !node.IsDir {
		return 1
	}
	count := 0
	for _, child := range node.Children {
		count += CountFiles(child)
	}
	return count
}

// FlattenTree flattens tree to array
func FlattenTree(node *model.TreeNode) []*model.TreeNode {
	var result []*model.TreeNode
	if node == nil {
		return result
	}
	result = append(result, node)
	for _, child := range node.Children {
		result = append(result, FlattenTree(child)...)
	}
	return result
}

// FilterTree filters tree by predicate
func FilterTree(node *model.TreeNode, fn func(*model.TreeNode) bool) *model.TreeNode {
	if node == nil {
		return nil
	}
	if !fn(node) {
		return nil
	}
	result := &model.TreeNode{
		Name:     node.Name,
		Path:     node.Path,
		IsDir:    node.IsDir,
		File:     node.File,
		Children: []*model.TreeNode{},
	}
	for _, child := range node.Children {
		filtered := FilterTree(child, fn)
		if filtered != nil {
			result.Children = append(result.Children, filtered)
		}
	}
	return result
}

// detectLanguage detects language from extension
func detectLanguage(path string) model.Language {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return model.LangGo
	case ".js", ".jsx", ".mjs":
		return model.LangJavaScript
	case ".ts", ".tsx", ".mts":
		return model.LangTypeScript
	case ".c", ".h":
		return model.LangC
	case ".py":
		return model.LangPython
	case ".rs":
		return model.LangRust
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".ico":
		return model.LangImage
	case ".mp3", ".wav", ".ogg", ".flac", ".aac":
		return model.LangAudio
	case ".mp4", ".webm", ".mov", ".avi":
		return model.LangVideo
	case ".pdf":
		return model.LangPDF
	case ".epub":
		return model.LangEPUB
	case ".json":
		return model.LangJSON
	case ".md", ".mdx":
		return model.LangMarkdown
	default:
		return model.LangUnknown
	}
}
