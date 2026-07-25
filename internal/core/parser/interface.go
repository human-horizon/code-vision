package parser

import (
	"github.com/human-horizon/code-vision/internal/core/model"
)

// Parser interface for parsing source files
type Parser interface {
	// Parse reads and parses a single file
	Parse(path string) (*model.File, error)
	// Extensions returns file extensions this parser handles
	Extensions() []string
	// Name returns parser name
	Name() string
}

// ParserRegistry manages available parsers
type ParserRegistry struct {
	parsers map[string]Parser
}

// NewRegistry creates a new parser registry
func NewRegistry() *ParserRegistry {
	return &ParserRegistry{
		parsers: make(map[string]Parser),
	}
}

// Register adds a parser to the registry
func (r *ParserRegistry) Register(p Parser) {
	for _, ext := range p.Extensions() {
		r.parsers[ext] = p
	}
}

// Get returns parser for given extension
func (r *ParserRegistry) Get(ext string) (Parser, bool) {
	p, ok := r.parsers[ext]
	return p, ok
}

// GetForFile returns parser for given file path
func (r *ParserRegistry) GetForFile(path string) (Parser, bool) {
	ext := getExtension(path)
	return r.Get(ext)
}

// DefaultRegistry returns registry with built-in parsers
func DefaultRegistry() *ParserRegistry {
	r := NewRegistry()
	r.Register(NewGoParser())
	r.Register(NewJSParser())
	r.Register(NewPythonParser())
	r.Register(NewRustParser())
	r.Register(NewJSONParser())
	r.Register(NewCParser())
	return r
}

// getExtension extracts extension from path (with dot)
func getExtension(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' || path[i] == '\\' {
			return ""
		}
	}
	return ""
}
