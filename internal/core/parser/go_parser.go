package parser

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// GoParser parses Go source files.
type GoParser struct{}

// NewGoParser creates a new Go parser.
func NewGoParser() *GoParser {
	return &GoParser{}
}

// Name returns parser name.
func (p *GoParser) Name() string {
	return "go"
}

// Extensions returns supported file extensions.
func (p *GoParser) Extensions() []string {
	return []string{".go"}
}

// Parse parses a Go source file.
func (p *GoParser) Parse(path string) (*model.File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, path, content, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse file: %w", err)
	}

	imports := extractGoImports(fset, node.Imports)
	exports := extractGoOutline(fset, node, content)

	file := &model.File{
		Path:    path,
		Lang:    model.LangGo,
		Size:    int64(len(content)),
		LOC:     countLines(content),
		Imports: imports,
		Exports: exports,
		Metrics: model.FileMetrics{
			LOC:         countLines(content),
			ImportCount: len(imports),
			ExportCount: len(exports),
			Complexity:  estimateComplexity(node),
			CommentLOC:  countCommentLines(node.Comments),
		},
	}

	return file, nil
}

func extractGoImports(fset *token.FileSet, imports []*ast.ImportSpec) []model.Import {
	result := make([]model.Import, 0, len(imports))
	for _, imp := range imports {
		path := ""
		if imp.Path != nil {
			path = strings.Trim(imp.Path.Value, "\"")
		}

		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		}

		kind := model.ImportDirect
		if name == "_" || name == "." {
			kind = model.ImportDynamic
		}

		result = append(result, model.Import{
			From: path,
			To:   name,
			Kind: kind,
			Line: fset.Position(imp.Pos()).Line,
		})
	}
	return result
}

func extractGoOutline(fset *token.FileSet, node *ast.File, content []byte) []model.Export {
	exports := make([]model.Export, 0)

	for _, decl := range node.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			exports = append(exports, describeFuncDecl(fset, d, content))
		case *ast.GenDecl:
			exports = append(exports, describeGenDecl(fset, d, content)...)
		}
	}

	return exports
}

func describeFuncDecl(fset *token.FileSet, decl *ast.FuncDecl, content []byte) model.Export {
	kind := "function"
	if decl.Recv != nil {
		kind = "method"
	}

	startLine := fset.Position(decl.Pos()).Line
	endLine := fset.Position(decl.End()).Line

	return model.Export{
		Name:            goFuncName(fset, decl),
		Kind:            kind,
		Line:            startLine,
		StartLine:       startLine,
		EndLine:         endLine,
		Signature:       goFuncSignature(fset, decl),
		ParsedSignature: goFuncParsedSignature(fset, decl),
		Doc:             cleanGoDoc(decl.Doc),
		Source:          extractLines(content, startLine, endLine),
	}
}

func describeGenDecl(fset *token.FileSet, decl *ast.GenDecl, content []byte) []model.Export {
	result := make([]model.Export, 0, len(decl.Specs))
	for _, spec := range decl.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			kind := "type"
			switch s.Type.(type) {
			case *ast.StructType:
				kind = "struct"
			case *ast.InterfaceType:
				kind = "interface"
			}
			startLine := fset.Position(s.Pos()).Line
			endLine := fset.Position(s.End()).Line
			result = append(result, model.Export{
				Name:      s.Name.Name,
				Kind:      kind,
				Line:      startLine,
				StartLine: startLine,
				EndLine:   endLine,
				Signature: typeSignature(fset, decl.Tok, s),
				Doc:       firstNonEmptyDoc(cleanGoDoc(s.Doc), cleanGoDoc(decl.Doc)),
				Source:    extractLines(content, startLine, endLine),
			})
		case *ast.ValueSpec:
			kind := strings.ToLower(decl.Tok.String())
			for i, name := range s.Names {
				startLine := fset.Position(name.Pos()).Line
				endLine := fset.Position(s.End()).Line
				result = append(result, model.Export{
					Name:      name.Name,
					Kind:      kind,
					Line:      startLine,
					StartLine: startLine,
					EndLine:   endLine,
					Signature: valueSignature(fset, decl.Tok, s, i),
					Doc:       firstNonEmptyDoc(cleanGoDoc(s.Doc), cleanGoDoc(decl.Doc)),
					Source:    extractLines(content, startLine, endLine),
				})
			}
		}
	}
	return result
}

func goFuncName(fset *token.FileSet, decl *ast.FuncDecl) string {
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return decl.Name.Name
	}
	receiver := goNodeString(fset, decl.Recv.List[0].Type)
	receiver = strings.TrimPrefix(receiver, "*")
	return receiver + "." + decl.Name.Name
}

func goFuncSignature(fset *token.FileSet, decl *ast.FuncDecl) string {
	var b strings.Builder
	b.WriteString("func ")
	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		b.WriteString("(")
		b.WriteString(fieldListInnerString(fset, decl.Recv))
		b.WriteString(") ")
	}
	b.WriteString(decl.Name.Name)
	b.WriteString(fieldListString(fset, decl.Type.Params))
	if decl.Type.Results != nil && len(decl.Type.Results.List) > 0 {
		b.WriteString(" ")
		if len(decl.Type.Results.List) == 1 && len(decl.Type.Results.List[0].Names) == 0 {
			b.WriteString(goNodeString(fset, decl.Type.Results.List[0].Type))
		} else {
			b.WriteString(fieldListString(fset, decl.Type.Results))
		}
	}
	return b.String()
}

func fieldListString(fset *token.FileSet, fields *ast.FieldList) string {
	if fields == nil || len(fields.List) == 0 {
		return "()"
	}
	return "(" + fieldListInnerString(fset, fields) + ")"
}

func goFuncParsedSignature(fset *token.FileSet, decl *ast.FuncDecl) *model.SignatureInfo {
	info := &model.SignatureInfo{
		Name:    decl.Name.Name,
		Params:  goFieldListParams(fset, decl.Type.Params),
		Returns: goFieldListTypes(fset, decl.Type.Results),
	}
	if info.Params == nil {
		info.Params = []model.Parameter{}
	}
	if info.Returns == nil {
		info.Returns = []string{}
	}
	return info
}

func goFieldListParams(fset *token.FileSet, fields *ast.FieldList) []model.Parameter {
	if fields == nil {
		return nil
	}
	var result []model.Parameter
	for _, field := range fields.List {
		typeText := goNodeString(fset, field.Type)
		if len(field.Names) == 0 {
			result = append(result, model.Parameter{Name: "", Type: typeText})
			continue
		}
		for _, name := range field.Names {
			result = append(result, model.Parameter{Name: name.Name, Type: typeText})
		}
	}
	return result
}

func goFieldListTypes(fset *token.FileSet, fields *ast.FieldList) []string {
	if fields == nil {
		return nil
	}
	var result []string
	for _, field := range fields.List {
		result = append(result, goNodeString(fset, field.Type))
	}
	return result
}

func fieldListInnerString(fset *token.FileSet, fields *ast.FieldList) string {
	parts := make([]string, 0, len(fields.List))
	for _, field := range fields.List {
		typeText := goNodeString(fset, field.Type)
		if len(field.Names) == 0 {
			parts = append(parts, typeText)
			continue
		}
		names := make([]string, 0, len(field.Names))
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
		parts = append(parts, strings.Join(names, ", ")+" "+typeText)
	}
	return strings.Join(parts, ", ")
}

func typeSignature(fset *token.FileSet, tok token.Token, spec *ast.TypeSpec) string {
	return fmt.Sprintf("%s %s %s", tok.String(), spec.Name.Name, goNodeString(fset, spec.Type))
}

func valueSignature(fset *token.FileSet, tok token.Token, spec *ast.ValueSpec, index int) string {
	parts := []string{tok.String(), spec.Names[index].Name}
	if spec.Type != nil {
		parts = append(parts, goNodeString(fset, spec.Type))
	}
	if index < len(spec.Values) {
		parts = append(parts, "=", goNodeString(fset, spec.Values[index]))
	}
	return strings.Join(parts, " ")
}

func cleanGoDoc(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	return strings.TrimSpace(group.Text())
}

func firstNonEmptyDoc(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func countCommentLines(groups []*ast.CommentGroup) int {
	count := 0
	for _, group := range groups {
		for _, comment := range group.List {
			count += strings.Count(comment.Text, "\n") + 1
		}
	}
	return count
}

// estimateComplexity estimates cyclomatic complexity.
func estimateComplexity(node *ast.File) int {
	complexity := 1

	ast.Inspect(node, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt,
			*ast.CaseClause, *ast.CommClause,
			*ast.SelectStmt, *ast.TypeSwitchStmt:
			complexity++
		}
		return true
	})

	return complexity
}

// countLines counts non-empty non-comment lines.
func countLines(content []byte) int {
	lines := bytes.Split(content, []byte{'\n'})
	count := 0
	for _, line := range lines {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 && !bytes.HasPrefix(trimmed, []byte("//")) {
			count++
		}
	}
	return count
}

func goNodeString(fset *token.FileSet, node any) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, node); err != nil {
		return ""
	}
	return strings.TrimSpace(buf.String())
}

func extractLines(content []byte, startLine, endLine int) string {
	lines := strings.Split(string(content), "\n")
	if startLine < 1 {
		startLine = 1
	}
	if endLine > len(lines) {
		endLine = len(lines)
	}
	if startLine > endLine {
		return ""
	}
	return strings.Join(lines[startLine-1:endLine], "\n")
}

// FormatNode returns formatted Go source from AST.
func FormatNode(node ast.Node) string {
	return goNodeString(token.NewFileSet(), node)
}
