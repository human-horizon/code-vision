package parser

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

type CParser struct{}

func NewCParser() *CParser {
	return &CParser{}
}

func (p *CParser) Name() string { return "C" }

func (p *CParser) Extensions() []string {
	return []string{".c", ".h"}
}

// Simple function pattern: return_type name(params) {
var cFuncSimple = regexp.MustCompile(`^\s*(?:(?:static|extern|inline|const|unsigned|signed|long|short|volatile)\s+)*\*?\s*(\w+(?:\s*\*+)?)\s+(\w+)\s*\(([^)]*)\)\s*;?\s*\{?\s*$`)

// Struct/enum/union
var cStructEnum = regexp.MustCompile(`^\s*(?:typedef\s+)?(struct|enum|union)\s+(\w+)\s*\{?\s*$`)

// Typedef
var cTypedef = regexp.MustCompile(`^\s*typedef\s+(.+?)\s+(\w+)\s*;\s*$`)

// #define
var cDefine = regexp.MustCompile(`^\s*#\s*define\s+(\w+)`)

// #include
var cInclude = regexp.MustCompile(`^\s*#\s*include\s+[<"](.+?)[>"]`)

// Comment detection
var cLineComment = regexp.MustCompile(`^\s*//`)
var cBlockStart = regexp.MustCompile(`/\*`)
var cBlockEnd = regexp.MustCompile(`\*/`)

func (p *CParser) Parse(path string) (*model.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	file := &model.File{
		Path:    path,
		Lang:    model.LangC,
		Exports: make([]model.Export, 0),
		Imports: make([]model.Import, 0),
	}

	scanner := bufio.NewScanner(f)
	lineNum := 0
	inBlockComment := false
	maxLines := 50000 // safety limit

	for scanner.Scan() {
		lineNum++
		if lineNum > maxLines {
			break
		}
		line := scanner.Text()

		// Handle block comments
		if inBlockComment {
			if cBlockEnd.MatchString(line) {
				inBlockComment = false
			}
			continue
		}
		if cBlockStart.MatchString(line) {
			if !cBlockEnd.MatchString(line) {
				inBlockComment = true
			}
			continue
		}
		if cLineComment.MatchString(line) {
			continue
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// #include
		if m := cInclude.FindStringSubmatch(trimmed); len(m) > 1 {
			file.Imports = append(file.Imports, model.Import{
				From: m[1],
				Line: lineNum,
			})
			continue
		}

		// #define
		if m := cDefine.FindStringSubmatch(trimmed); len(m) > 1 {
			file.Exports = append(file.Exports, model.Export{
				Name:      m[1],
				Kind:      "const",
				Line:      lineNum,
				StartLine: lineNum,
				EndLine:   lineNum,
				Signature: "#define " + m[1],
			})
			continue
		}

		// Functions
		if m := cFuncSimple.FindStringSubmatch(trimmed); len(m) > 3 {
			retType := strings.TrimSpace(m[1])
			name := strings.TrimSpace(m[2])
			params := strings.TrimSpace(m[3])

			sig := parseCSignature(name, params, retType)
			file.Exports = append(file.Exports, model.Export{
				Name:            name,
				Kind:            "function",
				Line:            lineNum,
				StartLine:       lineNum,
				EndLine:         lineNum,
				Signature:       retType + " " + name + "(" + params + ")",
				ParsedSignature: sig,
			})
			continue
		}

		// Struct/enum/union
		if m := cStructEnum.FindStringSubmatch(trimmed); len(m) > 2 {
			kind := m[1]
			name := m[2]
			file.Exports = append(file.Exports, model.Export{
				Name:      name,
				Kind:      kind,
				Line:      lineNum,
				StartLine: lineNum,
				EndLine:   lineNum,
				Signature: kind + " " + name,
			})
			continue
		}

		// Typedef
		if m := cTypedef.FindStringSubmatch(trimmed); len(m) > 2 {
			file.Exports = append(file.Exports, model.Export{
				Name:      m[2],
				Kind:      "type",
				Line:      lineNum,
				StartLine: lineNum,
				EndLine:   lineNum,
				Signature: "typedef " + strings.TrimSpace(m[1]) + " " + m[2],
			})
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return file, nil
}

func parseCSignature(name, params, retType string) *model.SignatureInfo {
	sig := &model.SignatureInfo{
		Name:    name,
		Params:  make([]model.Parameter, 0),
		Returns: make([]string, 0),
	}

	if retType != "" && retType != "void" {
		sig.Returns = append(sig.Returns, retType)
	}

	if params == "" || params == "void" {
		return sig
	}

	// Parse params: split by comma
	for _, p := range strings.Split(params, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if p == "..." {
			sig.Params = append(sig.Params, model.Parameter{Name: "...", Type: "..."})
			continue
		}

		parts := strings.Fields(p)
		if len(parts) == 0 {
			continue
		}

		if len(parts) == 1 {
			// Could be type-only (e.g. "int") or name-only
			sig.Params = append(sig.Params, model.Parameter{Type: parts[0]})
		} else {
			// Last word is name, rest is type
			pName := parts[len(parts)-1]
			pType := strings.Join(parts[:len(parts)-1], " ")

			// Handle pointer: "char *str" → type "char*", name "str"
			if strings.HasPrefix(pName, "*") {
				pType += "*"
				pName = strings.TrimPrefix(pName, "*")
			}

			sig.Params = append(sig.Params, model.Parameter{
				Name: pName,
				Type: pType,
			})
		}
	}

	return sig
}
