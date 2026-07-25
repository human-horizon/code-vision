package parser

import (
	"fmt"
	"os"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/rust"
)

// RustParser parses Rust source files via tree-sitter.
type RustParser struct{}

func NewRustParser() *RustParser {
	return &RustParser{}
}

func (p *RustParser) Name() string { return "rust" }

func (p *RustParser) Extensions() []string {
	return []string{".rs"}
}

func (p *RustParser) Parse(path string) (*model.File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	parser := sitter.NewParser()
	parser.SetLanguage(rust.GetLanguage())
	tree := parser.Parse(nil, content)
	root := tree.RootNode()

	exports := make([]model.Export, 0)
	imports := make([]model.Import, 0)

	p.walkNode(content, root, &exports)

	return &model.File{
		Path:    path,
		Lang:    model.LangRust,
		Size:    int64(len(content)),
		LOC:     countLines(content),
		Imports: imports,
		Exports: exports,
		Metrics: model.FileMetrics{
			LOC:         countLines(content),
			ImportCount: len(imports),
			ExportCount: len(exports),
		},
	}, nil
}

func (p *RustParser) walkNode(content []byte, node *sitter.Node, exports *[]model.Export) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "function_item":
		*exports = append(*exports, p.parseFunction(content, node))
	case "struct_item", "enum_item", "trait_item", "impl_item":
		*exports = append(*exports, p.parseTypeLike(content, node))
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		p.walkNode(content, node.Child(i), exports)
	}
}

func (p *RustParser) parseFunction(content []byte, node *sitter.Node) model.Export {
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
		case "ret_type":
			retType = strings.TrimSpace(strings.TrimPrefix(child.Content(content), "->"))
		}
	}

	sig := fmt.Sprintf("fn %s%s", name, params)
	if retType != "" {
		sig += " -> " + retType
	}

	return model.Export{
		Name:            name,
		Kind:            "function",
		Line:            int(node.StartPoint().Row) + 1,
		Signature:       sig,
		ParsedSignature: parseRustSignature(name, params, retType),
	}
}

func (p *RustParser) parseTypeLike(content []byte, node *sitter.Node) model.Export {
	name := ""
	kind := strings.TrimSuffix(node.Type(), "_item")
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "identifier" || child.Type() == "type_identifier" {
			name = child.Content(content)
			break
		}
	}
	return model.Export{
		Name:      name,
		Kind:      kind,
		Line:      int(node.StartPoint().Row) + 1,
		Signature: fmt.Sprintf("%s %s", kind, name),
	}
}

func parseRustSignature(name, params, ret string) *model.SignatureInfo {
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
		// Handle &self / &mut self / self
		if part == "self" || part == "&self" || part == "&mut self" || part == "mut self" {
			param.Name = part
			param.Type = "Self"
		} else if idx := strings.Index(part, ":"); idx > 0 {
			param.Name = strings.TrimSpace(part[:idx])
			param.Type = strings.TrimSpace(part[idx+1:])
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
