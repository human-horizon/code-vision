package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// JSParser parses JavaScript/TypeScript files.
type JSParser struct{}

// NewJSParser creates a new JS/TS parser.
func NewJSParser() *JSParser {
	return &JSParser{}
}

// Name returns parser name.
func (p *JSParser) Name() string {
	return "javascript"
}

// Extensions returns supported file extensions.
func (p *JSParser) Extensions() []string {
	return []string{".js", ".jsx", ".ts", ".tsx", ".mjs", ".mts"}
}

// Parse parses a JavaScript/TypeScript file.
func (p *JSParser) Parse(path string) (*model.File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	lang := model.LangJavaScript
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".ts" || ext == ".tsx" || ext == ".mts" {
		lang = model.LangTypeScript
	}

	text := string(content)
	imports := p.extractImports(text)
	exports := p.extractOutline(text)

	return &model.File{
		Path:    path,
		Lang:    lang,
		Size:    int64(len(content)),
		LOC:     countLines(content),
		Imports: imports,
		Exports: exports,
		Metrics: model.FileMetrics{
			LOC:         countLines(content),
			ImportCount: len(imports),
			ExportCount: len(exports),
			Complexity:  p.estimateComplexity(text),
			CommentLOC:  countJSCommentLines(text),
		},
	}, nil
}

func (p *JSParser) extractImports(content string) []model.Import {
	imports := make([]model.Import, 0)
	seen := make(map[string]bool)

	add := func(from, to string, kind model.ImportKind, index int) {
		key := fmt.Sprintf("%s:%s:%s", from, to, kind)
		if from == "" || seen[key] {
			return
		}
		seen[key] = true
		imports = append(imports, model.Import{
			From: from,
			To:   to,
			Kind: kind,
			Line: lineNumber(content, index),
		})
	}

	patterns := []struct {
		re   *regexp.Regexp
		kind model.ImportKind
	}{
		{regexp.MustCompile(`(?m)^\s*import\s+(?:type\s+)?([^'";]+?)\s+from\s+['"]([^'"]+)['"]`), model.ImportDirect},
		{regexp.MustCompile(`(?m)^\s*import\s+['"]([^'"]+)['"]`), model.ImportDirect},
		{regexp.MustCompile(`require\s*\(\s*['"]([^'"]+)['"]\s*\)`), model.ImportDynamic},
		{regexp.MustCompile(`import\s*\(\s*['"]([^'"]+)['"]\s*\)`), model.ImportDynamic},
	}

	for _, pattern := range patterns {
		matches := pattern.re.FindAllStringSubmatchIndex(content, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if pattern.re.NumSubexp() == 2 {
				to := strings.TrimSpace(content[match[2]:match[3]])
				from := content[match[4]:match[5]]
				add(from, compactSpaces(to), pattern.kind, match[0])
				continue
			}
			from := content[match[2]:match[3]]
			add(from, "", pattern.kind, match[0])
		}
	}

	return imports
}

func (p *JSParser) extractOutline(content string) []model.Export {
	outline := make([]model.Export, 0)
	seen := make(map[string]bool)

	addWithParsed := func(name, kind, signature string, parsed *model.SignatureInfo, index int) {
		if name == "" || !isTopLevel(content, index) {
			return
		}
		key := fmt.Sprintf("%s:%s:%d", kind, name, lineNumber(content, index))
		if seen[key] {
			return
		}
		seen[key] = true
		outline = append(outline, model.Export{
			Name:            name,
			Kind:            kind,
			Line:            lineNumber(content, index),
			Signature:       compactSpaces(signature),
			ParsedSignature: parsed,
			Doc:             docBefore(content, index),
		})
	}

	declarations := []struct {
		re        *regexp.Regexp
		kind      string
		nameGroup int
	}{
		{regexp.MustCompile(`(?m)^\s*(?:export\s+(?:default\s+)?)?(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)\s*\(([^\n{;)]*)\)(?:\s*:\s*([^{=;\n]+))?`), "function", 1},
		{regexp.MustCompile(`(?m)^\s*(?:export\s+(?:default\s+)?)?class\s+([A-Za-z_$][\w$]*)(?:\s+extends\s+[^\n{]+)?(?:\s+implements\s+[^\n{]+)?`), "class", 1},
		{regexp.MustCompile(`(?m)^\s*(?:export\s+)?interface\s+([A-Za-z_$][\w$]*)(?:\s+extends\s+[^\n{]+)?`), "interface", 1},
		{regexp.MustCompile(`(?m)^\s*(?:export\s+)?type\s+([A-Za-z_$][\w$]*)\s*=\s*[^;\n]+`), "type", 1},
		{regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)(?:\s*:\s*[^=;\n]+)?(?:\s*=\s*[^;\n]+)?`), "variable", 1},
	}

	for _, declaration := range declarations {
		matches := declaration.re.FindAllStringSubmatchIndex(content, -1)
		for _, match := range matches {
			if len(match) <= declaration.nameGroup*2+1 {
				continue
			}
			nameStart := match[declaration.nameGroup*2]
			nameEnd := match[declaration.nameGroup*2+1]
			if nameStart < 0 || nameEnd < 0 {
				continue
			}
			name := content[nameStart:nameEnd]
			signature := firstLine(content[match[0]:match[1]])
			parsed := (*model.SignatureInfo)(nil)
			if declaration.kind == "function" && len(match) >= 8 {
				params := ""
				if match[4] >= 0 && match[5] >= 0 {
					params = content[match[4]:match[5]]
				}
				ret := ""
				if match[6] >= 0 && match[7] >= 0 {
					ret = strings.TrimSpace(content[match[6]:match[7]])
				}
				parsed = parseJSSignature(name, params, ret)
			}
			addWithParsed(name, declaration.kind, signature, parsed, match[0])
		}
	}

	exportListRe := regexp.MustCompile(`(?m)^\s*export\s+\{([^}]+)\}`)
	for _, match := range exportListRe.FindAllStringSubmatchIndex(content, -1) {
		items := strings.Split(content[match[2]:match[3]], ",")
		for _, item := range items {
			name := strings.TrimSpace(strings.Split(item, " as ")[0])
			addWithParsed(name, "export", "export { "+strings.TrimSpace(item)+" }", nil, match[0])
		}
	}

	moduleExportRe := regexp.MustCompile(`(?m)^\s*module\.exports\s*=\s*([^\n;]+)`)
	for _, match := range moduleExportRe.FindAllStringSubmatchIndex(content, -1) {
		addWithParsed("module.exports", "commonjs", firstLine(content[match[0]:match[1]]), nil, match[0])
	}

	return outline
}

func (p *JSParser) estimateComplexity(content string) int {
	complexity := 1
	patterns := []string{
		`\bif\s*\(`,
		`\belse\s+if\s*\(`,
		`\bfor\s*\(`,
		`\bwhile\s*\(`,
		`\bcase\s+`,
		`\bcatch\s*\(`,
		`\?\s*[^:]+\s*:`,
		`\b&&\b`,
		`\b\|\|\b`,
	}
	for _, pattern := range patterns {
		complexity += len(regexp.MustCompile(pattern).FindAllString(content, -1))
	}
	return complexity
}

func isTopLevel(content string, index int) bool {
	depth := 0
	inString := rune(0)
	escaped := false
	for _, r := range content[:index] {
		if inString != 0 {
			if escaped {
				escaped = false
				continue
			}
			if r == '\\' {
				escaped = true
				continue
			}
			if r == inString {
				inString = 0
			}
			continue
		}
		if r == '\'' || r == '"' || r == '`' {
			inString = r
			continue
		}
		switch r {
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		}
	}
	return depth == 0
}

func lineNumber(content string, index int) int {
	if index <= 0 {
		return 1
	}
	return strings.Count(content[:index], "\n") + 1
}

func docBefore(content string, index int) string {
	prefix := content[:index]
	lines := strings.Split(prefix, "\n")
	if len(lines) == 0 {
		return ""
	}

	docs := make([]string, 0)
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			if len(docs) > 0 {
				break
			}
			continue
		}
		if strings.HasPrefix(line, "//") {
			docs = append([]string{strings.TrimSpace(strings.TrimPrefix(line, "//"))}, docs...)
			continue
		}
		if strings.HasSuffix(line, "*/") {
			block := []string{}
			for j := i; j >= 0; j-- {
				current := strings.TrimSpace(lines[j])
				block = append([]string{cleanJSBlockCommentLine(current)}, block...)
				if strings.HasPrefix(current, "/*") {
					return compactDoc(strings.Join(block, "\n"))
				}
			}
		}
		break
	}

	return compactDoc(strings.Join(docs, "\n"))
}

func cleanJSBlockCommentLine(line string) string {
	line = strings.TrimPrefix(line, "/**")
	line = strings.TrimPrefix(line, "/*")
	line = strings.TrimSuffix(line, "*/")
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "*")
	return strings.TrimSpace(line)
}

func compactDoc(doc string) string {
	lines := strings.Split(doc, "\n")
	clean := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			clean = append(clean, line)
		}
	}
	return strings.Join(clean, "\n")
}

func compactSpaces(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func parseJSSignature(name, params, ret string) *model.SignatureInfo {
	info := &model.SignatureInfo{
		Name:    name,
		Params:  []model.Parameter{},
		Returns: []string{},
	}
	for _, p := range strings.Split(params, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		param := model.Parameter{}
		if idx := strings.Index(p, ":"); idx > 0 {
			param.Name = strings.TrimSpace(p[:idx])
			param.Type = strings.TrimSpace(p[idx+1:])
		} else {
			param.Type = p
		}
		info.Params = append(info.Params, param)
	}
	if ret != "" {
		info.Returns = append(info.Returns, ret)
	}
	return info
}

func firstLine(value string) string {
	value = strings.TrimSpace(value)
	line := strings.Split(value, "\n")[0]
	return strings.TrimSpace(line)
}

func countJSCommentLines(content string) int {
	count := 0
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			count++
		}
	}
	return count
}

// JSONParser parses JSON files.
type JSONParser struct{}

// NewJSONParser creates a new JSON parser.
func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

// Name returns parser name.
func (p *JSONParser) Name() string {
	return "json"
}

// Extensions returns supported file extensions.
func (p *JSONParser) Extensions() []string {
	return []string{".json"}
}

// Parse parses a JSON file.
func (p *JSONParser) Parse(path string) (*model.File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var data map[string]any
	_ = json.Unmarshal(content, &data)

	file := &model.File{
		Path: path,
		Lang: model.LangJSON,
		Size: int64(len(content)),
		LOC:  countLines(content),
		Metrics: model.FileMetrics{
			LOC: countLines(content),
		},
	}

	if strings.HasSuffix(path, "package.json") {
		for _, section := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
			deps, ok := data[section].(map[string]any)
			if !ok {
				continue
			}
			for dep := range deps {
				file.Imports = append(file.Imports, model.Import{From: dep, Kind: model.ImportDirect})
			}
		}
	}

	return file, nil
}
