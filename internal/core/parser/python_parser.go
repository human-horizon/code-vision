package parser

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/python"
)

// PythonParser parses Python source files via tree-sitter.
type PythonParser struct{}

func NewPythonParser() *PythonParser {
	return &PythonParser{}
}

func (p *PythonParser) Name() string { return "python" }

func (p *PythonParser) Extensions() []string {
	return []string{".py"}
}

func (p *PythonParser) Parse(path string) (*model.File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	parser := sitter.NewParser()
	parser.SetLanguage(python.GetLanguage())
	tree := parser.Parse(nil, content)
	root := tree.RootNode()

	exports := make([]model.Export, 0)
	imports := make([]model.Import, 0)

	for i := 0; i < int(root.ChildCount()); i++ {
		node := root.Child(i)
		switch node.Type() {
		case "function_definition":
			exports = append(exports, p.parseFunction(content, node))
		case "class_definition":
			exports = append(exports, p.parseClass(content, node))
		}
	}

	return &model.File{
		Path:    path,
		Lang:    model.LangPython,
		Size:    int64(len(content)),
		LOC:     countLines(content),
		Imports: imports,
		Exports: exports,
		Metrics: model.FileMetrics{
			LOC:         countLines(content),
			ImportCount: len(imports),
			ExportCount: len(exports),
			Complexity:  p.estimateComplexity(string(content)),
		},
	}, nil
}

func (p *PythonParser) parseFunction(content []byte, node *sitter.Node) model.Export {
	name := ""
	params := ""
	retType := ""

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "identifier":
			name = child.Content(content)
		case "parameters":
			params = child.Content(content)
		case "type":
			retType = child.Content(content)
		}
	}

	sig := fmt.Sprintf("def %s%s", name, params)
	if retType != "" {
		sig += " -> " + retType
	}

	return model.Export{
		Name:            name,
		Kind:            "function",
		Line:            int(node.StartPoint().Row) + 1,
		Signature:       sig,
		ParsedSignature: parsePythonSignature(name, params, retType),
	}
}

func (p *PythonParser) parseClass(content []byte, node *sitter.Node) model.Export {
	name := ""
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "identifier" {
			name = child.Content(content)
			break
		}
	}
	return model.Export{
		Name:      name,
		Kind:      "class",
		Line:      int(node.StartPoint().Row) + 1,
		Signature: fmt.Sprintf("class %s", name),
	}
}

func parsePythonSignature(name, params, ret string) *model.SignatureInfo {
	info := &model.SignatureInfo{
		Name:    name,
		Params:  []model.Parameter{},
		Returns: []string{},
	}
	inner := strings.TrimPrefix(params, "(")
	inner = strings.TrimSuffix(inner, ")")
	for _, part := range splitTopLevel(inner, ',') {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		param := model.Parameter{}
		if idx := strings.Index(part, ":"); idx > 0 {
			param.Name = strings.TrimSpace(part[:idx])
			param.Type = strings.TrimSpace(part[idx+1:])
			if eq := strings.Index(param.Type, "="); eq > 0 {
				param.Type = strings.TrimSpace(param.Type[:eq])
			}
		} else {
			param.Name = part
		}
		info.Params = append(info.Params, param)
	}
	if ret != "" {
		info.Returns = append(info.Returns, ret)
	}
	return info
}

func (p *PythonParser) estimateComplexity(content string) int {
	complexity := 1
	patterns := []string{
		`\bif\b`, `\belif\b`, `\bfor\b`, `\bwhile\b`,
		`\bexcept\b`, `\bwith\b`, `\band\b`, `\bor\b`,
	}
	for _, pattern := range patterns {
		complexity += len(regexp.MustCompile(pattern).FindAllString(content, -1))
	}
	return complexity
}

func splitTopLevel(s string, sep rune) []string {
	var parts []string
	var current strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '[', '{', '<':
			depth++
		case ')', ']', '}', '>':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				parts = append(parts, current.String())
				current.Reset()
				continue
			}
		}
		current.WriteRune(r)
	}
	parts = append(parts, current.String())
	return parts
}
