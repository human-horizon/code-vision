package vision

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/human-horizon/code-vision/internal/core/model"
)

const OutputDir = "code-vision"

type RenderOptions struct {
	OutDir string
}

func DefaultRenderOptions(projectRoot string) RenderOptions {
	return RenderOptions{
		OutDir: OutputDir,
	}
}

func NormalizeRenderOptions(projectRoot string, opts RenderOptions) (RenderOptions, error) {
	if opts.OutDir == "" {
		opts.OutDir = OutputDir
	}

	expandedOut, err := expandHomePath(opts.OutDir)
	if err != nil {
		return opts, err
	}
	opts.OutDir = expandedOut

	absOut, err := filepath.Abs(opts.OutDir)
	if err != nil {
		return opts, fmt.Errorf("resolve output dir: %w", err)
	}
	absRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return opts, fmt.Errorf("resolve project root: %w", err)
	}
	if rel, err := filepath.Rel(absOut, absRoot); err == nil && (rel == "." || !strings.HasPrefix(rel, "..")) {
		return opts, fmt.Errorf("output dir must not be project root or its parent: %s", absOut)
	}
	opts.OutDir = absOut
	return opts, nil
}

func expandHomePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path, fmt.Errorf("resolve home dir: %w", err)
		}
		if path == "~" {
			return home, nil
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
	}
	return path, nil
}

func GenerateReports(project *model.Project, path string) error {
	opts := DefaultRenderOptions(path)
	return GenerateReportsWithOptions(project, path, opts)
}

func GenerateReportsWithOptions(project *model.Project, path string, opts RenderOptions) error {
	options, err := NormalizeRenderOptions(project.Root, opts)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(options.OutDir); err != nil {
		return fmt.Errorf("clean output dir: %w", err)
	}
	return writeReports(project, options, true)
}

func UpdateReports(project *model.Project, path string) error {
	opts := DefaultRenderOptions(path)
	return UpdateReportsWithOptions(project, path, opts)
}

func UpdateReportsWithOptions(project *model.Project, path string, opts RenderOptions) error {
	options, err := NormalizeRenderOptions(project.Root, opts)
	if err != nil {
		return err
	}
	return writeReports(project, options, false)
}

func writeReports(project *model.Project, opts RenderOptions, clean bool) error {
	if err := os.MkdirAll(opts.OutDir, 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}
	return writeHTMLReports(project, opts.OutDir, clean)
}

func writeHTMLReports(project *model.Project, outDir string, clean bool) error {
	if clean {
		if err := os.RemoveAll(outDir); err != nil {
			return fmt.Errorf("clean html dir: %w", err)
		}
	}

	sourceLinkFn := func(relPath string) string {
		filesDir := filepath.Join(outDir, "files")
		pagePath := filepath.Join(filesDir, relPath+".html")
		pageAbs, err := filepath.Abs(pagePath)
		if err != nil {
			pageAbs = pagePath
		}
		return relLink(pageAbs, filepath.Join(project.Root, relPath))
	}

	pages, err := BuildHTMLReports(project, sourceLinkFn)
	if err != nil {
		return err
	}

	for key, data := range pages {
		fullPath := filepath.Join(outDir, key)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return fmt.Errorf("create html dir: %w", err)
		}
		if err := os.WriteFile(fullPath, data, 0644); err != nil {
			return fmt.Errorf("write html file: %w", err)
		}
	}
	fmt.Printf("Generated: %s\n", filepath.Join(outDir, "index.html"))
	return nil
}

func BuildHTMLReports(project *model.Project, sourceLinkFn func(relPath string) string) (map[string][]byte, error) {
	pages := make(map[string][]byte)
	pages["index.html"] = buildIndexPage(project)

	for _, file := range project.Files {
		base := filepath.Base(file.Path)
		if skipPatterns[base] {
			continue
		}
		relPath, err := filepath.Rel(project.Root, file.Path)
		if err != nil || strings.HasPrefix(relPath, "..") || relPath == "." {
			continue
		}
		key := filepath.ToSlash(filepath.Join("files", relPath+".html"))
		sourceLink := sourceLinkFn(relPath)
		pages[key] = buildFilePage(&file, relPath, sourceLink)
	}

	return pages, nil
}

func buildFilePage(file *model.File, relPath string, sourceLink string) []byte {
	content := describeFile(file, relPath, sourceLink)
	h := mdBodyToHTML(content)
	nav := fmt.Sprintf(`<nav><a href="%s">← Back to index</a></nav>`, htmlBackLink(relPath))
	return []byte(wrapHTML(relPath+" — Code Vision", nav+"<main>"+h+"</main>"))
}

func buildIndexPage(project *model.Project) []byte {
	var items strings.Builder
	for _, file := range project.Files {
		relPath, err := filepath.Rel(project.Root, file.Path)
		if err != nil || strings.HasPrefix(relPath, "..") || relPath == "." {
			continue
		}
		link := filepath.ToSlash(filepath.Join("files", relPath+".html"))
		icon := langIcon(string(file.Lang))
		fmt.Fprintf(&items, `<li><a href="%s"><span class="fi">%s</span> %s</a></li>`, html.EscapeString(link), icon, html.EscapeString(filepath.ToSlash(relPath)))
		items.WriteString("\n")
	}
	body := fmt.Sprintf(`<h1>🧭 %s</h1><p>Generated by Code Vision.</p><ul>%s</ul>`, html.EscapeString(project.Name), items.String())
	return []byte(wrapHTML(project.Name+" — Code Vision", body))
}

func htmlBackLink(relPath string) string {
	dir := filepath.ToSlash(filepath.Dir(relPath))
	depth := 1
	if dir != "." {
		depth += len(strings.Split(dir, "/"))
	}
	return strings.Repeat("../", depth) + "index.html"
}

func mdBodyToHTML(md string) string {
	lines := strings.Split(md, "\n")
	var buf strings.Builder
	inList := false
	inDetails := false
	inCode := false
	var codeLines []string
	var codeLang string

	flushList := func() {
		if inList {
			buf.WriteString("</ul>\n")
			inList = false
		}
	}
	closeDetails := func() {
		flushList()
		if inDetails {
			buf.WriteString("</details>\n")
			inDetails = false
		}
	}
	flushCode := func() {
		if !inCode {
			return
		}
		inCode = false
		source := strings.Join(codeLines, "\n")
		codeLines = nil
		highlighted, err := highlightCode(source, codeLang)
		if err != nil {
			highlighted = "<pre><code>" + html.EscapeString(source) + "</code></pre>"
		}
		buf.WriteString("<div class=\"highlight\">\n")
		buf.WriteString(highlighted)
		buf.WriteString("\n</div>\n")
	}

	for _, line := range lines {
		if inCode {
			if strings.TrimSpace(line) == "```" {
				flushCode()
				continue
			}
			codeLines = append(codeLines, line)
			continue
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flushList()
			continue
		}
		if strings.HasPrefix(line, "# ") {
			closeDetails()
			buf.WriteString("<h1>" + inlineHTML(line[2:]) + "</h1>\n")
			continue
		}
		if strings.HasPrefix(line, "## ") {
			closeDetails()
			buf.WriteString("<details>\n<summary>" + inlineHTML(line[3:]) + "</summary>\n")
			inDetails = true
			continue
		}
		if strings.HasPrefix(line, "### ") {
			flushList()
			buf.WriteString("<h3>" + inlineHTML(line[4:]) + "</h3>\n")
			continue
		}
		if strings.HasPrefix(line, "> ") {
			flushList()
			buf.WriteString("<blockquote>" + inlineHTML(line[2:]) + "</blockquote>\n")
			continue
		}
		if strings.HasPrefix(line, "- ") {
			if !inList {
				buf.WriteString("<ul>\n")
				inList = true
			}
			buf.WriteString("<li>" + inlineHTML(line[2:]) + "</li>\n")
			continue
		}
		if strings.HasPrefix(line, "```") {
			flushList()
			codeLang = strings.TrimSpace(line[3:])
			inCode = true
			continue
		}
		flushList()
		buf.WriteString("<p>" + inlineHTML(line) + "</p>\n")
	}
	flushCode()
	closeDetails()
	return buf.String()
}

func highlightCode(source, lang string) (string, error) {
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	style := styles.Get("gruvbox")
	if style == nil {
		style = styles.Fallback
	}
	formatter := chromahtml.New(chromahtml.Standalone(false), chromahtml.WithClasses(false))
	iterator, err := lexer.Tokenise(nil, source)
	if err != nil {
		return "", err
	}
	var buf strings.Builder
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func highlightInlineCode(source, lang string) string {
	highlighted, err := highlightCode(source, lang)
	if err != nil {
		return html.EscapeString(source)
	}
	re := regexp.MustCompile(`<code>(?s)(.*?)</code>`)
	m := re.FindStringSubmatch(highlighted)
	if len(m) < 2 {
		return html.EscapeString(source)
	}
	inner := strings.TrimSpace(m[1])
	inner = regexp.MustCompile(`^<span[^>]*><span[^>]*>`).ReplaceAllString(inner, "")
	inner = regexp.MustCompile(`</span></span>$`).ReplaceAllString(inner, "")
	return inner
}

func fileExtLang(relPath string) string {
	ext := strings.ToLower(filepath.Ext(relPath))
	switch ext {
	case ".go":
		return "go"
	case ".js", ".jsx":
		return "javascript"
	case ".ts", ".tsx":
		return "typescript"
	case ".json":
		return "json"
	case ".css":
		return "css"
	case ".md":
		return "markdown"
	case ".yml", ".yaml":
		return "yaml"
	case ".c", ".h":
		return "c"
	case ".toml":
		return "toml"
	case ".dockerfile":
		return "dockerfile"
	default:
		return "text"
	}
}

func chromaLang(lang string) string {
	m := map[string]string{
		"go":         "go",
		"javascript": "javascript",
		"typescript": "typescript",
		"python":     "python",
		"rust":       "rust",
		"json":       "json",
		"css":        "css",
		"c":          "c",
		"markdown":   "markdown",
		"dockerfile": "dockerfile",
		"makefile":   "makefile",
		"yaml":       "yaml",
		"yml":        "yaml",
		"toml":       "toml",
	}
	if v, ok := m[strings.ToLower(lang)]; ok {
		return v
	}
	return "text"
}

func inlineHTML(s string) string {
	reBold := regexp.MustCompile(`\*\*(.+?)\*\*`)
	s = reBold.ReplaceAllStringFunc(s, func(m string) string {
		return "<strong>" + html.EscapeString(m[2:len(m)-2]) + "</strong>"
	})
	reCode2 := regexp.MustCompile("``(.+?)``")
	s = reCode2.ReplaceAllString(s, "<code>$1</code>")
	reCode := regexp.MustCompile("`(.+?)`")
	s = reCode.ReplaceAllString(s, "<code>$1</code>")
	reLink := regexp.MustCompile(`\[(.+?)\]\((.+?)\)`)
	s = reLink.ReplaceAllString(s, `<a href="$2">$1</a>`)
	return s
}

func wrapHTML(title string, body string) string {
	const tmpl = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{background:#282828;color:#ebdbb2;font:15px/1.55 -apple-system,sans-serif;max-width:1100px;margin:32px auto;padding:0 32px}
a{color:#83a598;text-decoration:none}a:hover{color:#8ec07c;text-decoration:underline}
nav{margin-bottom:24px;padding-bottom:16px;border-bottom:1px solid #504945}
ul{list-style:none;padding:0}li{padding:6px 0;border-bottom:1px solid #504945;white-space:nowrap;overflow-x:auto}li::-webkit-scrollbar{display:none}li{scrollbar-width:none;-ms-overflow-style:none}
h1{font-size:1.6em;margin-bottom:12px;color:#fbf1c7}h2{font-size:1.2em;margin:24px 0 12px;padding-bottom:6px;border-bottom:1px solid #504945;color:#fbf1c7}h3{font-size:1em;margin:16px 0 8px;color:#fbf1c7}
code{background:#1d2021;padding:2px 6px;border-radius:4px;font-size:.9em;color:#fabd2f}
code.sig{background:transparent;padding:0;color:inherit}
.sig-kw{color:#fe8019}
.sig-name{color:#b8bb26}
.sig-arg{color:#ebdbb2}
.sig-type{color:#fabd2f}
.sig-punct{color:#928374}
pre{background:#1d2021;border:1px solid #504945;border-radius:8px;padding:16px;overflow:auto;margin:8px 0;max-height:60vh}
p{margin:8px 0}.fi{width:24px;display:inline-block;text-align:center}
blockquote{border-left:3px solid #83a598;padding-left:16px;margin:12px 0;color:#928374}
details{border:1px solid #504945;border-radius:8px;margin:16px 0;background:#32302f;padding:16px}
summary{margin:-16px -16px 12px;padding:12px 16px;cursor:pointer;font-weight:600;color:#ebdbb2;list-style:none}
summary::-webkit-details-marker{display:none}
details[open] summary{border-bottom:1px solid #504945;margin-bottom:16px}
.highlight pre{background:#1d2021;border:1px solid #504945;border-radius:8px;padding:16px;overflow:auto;max-height:60vh}
</style>
</head>
<body>%s
<script>
(function(){
  if (window.__cvEvents || !window.EventSource) return;
  try {
    window.__cvEvents = new EventSource('/events');
    window.__cvEvents.onmessage = function(e) {
      if (e.data === 'reload') location.reload();
    };
  } catch (e) {}
})();
</script>
</body>
</html>
`
	return fmt.Sprintf(tmpl, html.EscapeString(title), body)
}

func relLink(pagePath, sourcePath string) string {
	rel, err := filepath.Rel(filepath.Dir(pagePath), sourcePath)
	if err != nil {
		return filepath.ToSlash(sourcePath)
	}
	return filepath.ToSlash(rel)
}

var skipPatterns = map[string]bool{
	".DS_Store": true,
	"Thumbs.db": true,
	".gitkeep":  true,
}

func describeFile(file *model.File, relPath string, sourceLink string) string {
	raw, _ := os.ReadFile(file.Path)
	content := string(raw)
	if cfg, ok := describeConfigFile(file, content, relPath, sourceLink); ok {
		return cfg
	}
	if isAssetFile(file) {
		return describeAssetFile(file, relPath, sourceLink)
	}
	return describeCodeFile(file, content, relPath, sourceLink)
}

func describeCodeFile(file *model.File, content string, relPath string, sourceLink string) string {
	var b strings.Builder
	icon := langIcon(string(file.Lang))
	b.WriteString(fmt.Sprintf("# %s %s\n\n", icon, relPath))
	b.WriteString(fmt.Sprintf("> 🔗 [Open original file](%s)\n\n", sourceLink))
	b.WriteString("## 🔍 Overview\n\n")
	b.WriteString(fmt.Sprintf("- 📍 **Path:** `%s`\n", relPath))
	b.WriteString(fmt.Sprintf("- 🛠️ **Language:** %s\n", file.Lang))
	b.WriteString(fmt.Sprintf("- 📦 **Size:** %s\n", formatSizeBytes(file.Size)))
	b.WriteString(fmt.Sprintf("- 📏 **Lines:** %d\n", file.LOC))
	b.WriteString(fmt.Sprintf("- 🧮 **Complexity:** %d\n", file.Metrics.Complexity))
	if file.Metrics.CommentLOC > 0 {
		b.WriteString(fmt.Sprintf("- 💬 **Comment lines:** %d\n", file.Metrics.CommentLOC))
	}
	b.WriteString("\n")
	if len(file.Exports) > 0 {
		b.WriteString("## 🧭 Outline\n\n")
		for _, item := range file.Exports {
			b.WriteString(formatOutlineItem(item, string(file.Lang)))
		}
	}
	if len(file.Imports) > 0 {
		b.WriteString("## 📥 Imports\n\n")
		for _, imp := range file.Imports {
			name := imp.From
			if imp.To != "" {
				name = fmt.Sprintf("%s → %s", imp.From, imp.To)
			}
			line := ""
			if imp.Line > 0 {
				line = fmt.Sprintf(" · line %d", imp.Line)
			}
			b.WriteString(fmt.Sprintf("- 📦 `%s`%s\n", name, line))
		}
		b.WriteString("\n")
	}
	b.WriteString("## 📄 Source\n\n")
	b.WriteString(fmt.Sprintf("```%s\n%s\n```\n", chromaLang(string(file.Lang)), content))
	return b.String()
}

func formatOutlineItem(item model.Export, lang string) string {
	icon := exportIcon(item.Kind)
	line := ""
	if item.Line > 0 {
		line = fmt.Sprintf(" · line %d", item.Line)
	}
	sigHTML := renderOutlineSignature(item, lang)
	doc := ""
	if item.Doc != "" {
		doc = " — " + firstLine(item.Doc)
	}
	return fmt.Sprintf("- %s <code class=\"sig\">%s</code>%s%s\n", icon, sigHTML, line, doc)
}

func renderOutlineSignature(item model.Export, lang string) string {
	if item.ParsedSignature != nil {
		return renderParsedSignature(item.Kind, item.ParsedSignature)
	}
	sig := item.Signature
	if sig == "" {
		sig = item.Name
	}
	sig = strings.Join(strings.Fields(sig), " ")
	return highlightInlineCode(sig, chromaLang(lang))
}

func renderParsedSignature(kind string, info *model.SignatureInfo) string {
	var b strings.Builder
	switch kind {
	case "function", "method":
		b.WriteString(`<span class="sig-kw">func</span> `)
		b.WriteString(fmt.Sprintf(`<span class="sig-name">%s</span>`, html.EscapeString(info.Name)))
		b.WriteString(`<span class="sig-punct">(</span>`)
		for i, p := range info.Params {
			if i > 0 {
				b.WriteString(`<span class="sig-punct">, </span>`)
			}
			if p.Name != "" {
				b.WriteString(fmt.Sprintf(`<span class="sig-arg">%s</span> `, html.EscapeString(p.Name)))
			}
			b.WriteString(fmt.Sprintf(`<span class="sig-type">%s</span>`, html.EscapeString(p.Type)))
		}
		b.WriteString(`<span class="sig-punct">)</span>`)
		if len(info.Returns) > 0 {
			b.WriteString(` `)
			if len(info.Returns) > 1 {
				b.WriteString(`<span class="sig-punct">(</span>`)
			}
			for i, r := range info.Returns {
				if i > 0 {
					b.WriteString(`<span class="sig-punct">, </span>`)
				}
				b.WriteString(fmt.Sprintf(`<span class="sig-type">%s</span>`, html.EscapeString(r)))
			}
			if len(info.Returns) > 1 {
				b.WriteString(`<span class="sig-punct">)</span>`)
			}
		}
	default:
		b.WriteString(fmt.Sprintf(`<span class="sig-name">%s</span>`, html.EscapeString(info.Name)))
	}
	return b.String()
}

func firstLine(value string) string {
	value = strings.TrimSpace(value)
	line := strings.Split(value, "\n")[0]
	return strings.TrimSpace(line)
}

func describeAssetFile(file *model.File, relPath string, sourceLink string) string {
	var b strings.Builder
	icon := langIcon(string(file.Lang))
	b.WriteString(fmt.Sprintf("# %s %s\n\n", icon, relPath))
	b.WriteString(fmt.Sprintf("> 🔗 [Open original file](%s)\n\n", sourceLink))
	b.WriteString("## 🧾 File Info\n\n")
	b.WriteString(fmt.Sprintf("- 📍 **Path:** `%s`\n", relPath))
	b.WriteString(fmt.Sprintf("- 🗂️ **Kind:** %s asset\n", file.Lang))
	b.WriteString(fmt.Sprintf("- 📦 **Size:** %s\n", formatSizeBytes(file.Size)))
	b.WriteString("\n")
	return b.String()
}

func describeConfigFile(file *model.File, content string, relPath string, sourceLink string) (string, bool) {
	kind, ok := configKind(relPath)
	if !ok {
		return "", false
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s %s\n\n", configIcon(kind), relPath))
	b.WriteString(fmt.Sprintf("> 🔗 [Open original file](%s)\n\n", sourceLink))
	b.WriteString("## 🧾 Purpose\n\n")
	b.WriteString("- " + configPurpose(kind) + "\n")
	b.WriteString(fmt.Sprintf("- 📦 **Size:** %s\n", formatSizeBytes(file.Size)))
	if file.LOC > 0 {
		b.WriteString(fmt.Sprintf("- 📏 **Lines:** %d\n", file.LOC))
	}
	b.WriteString("\n")
	settings := configSettings(kind, content)
	if len(settings) > 0 {
		b.WriteString("## ⚙️ Key Settings\n\n")
		for _, s := range settings {
			b.WriteString("- " + s + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("## 📄 Source\n\n")
	b.WriteString(fmt.Sprintf("```%s\n%s\n```\n", chromaLang(fileExtLang(relPath)), content))
	return b.String(), true
}

func configKind(relPath string) (string, bool) {
	name := strings.ToLower(filepath.Base(relPath))
	slash := filepath.ToSlash(strings.ToLower(relPath))
	switch {
	case name == "package.json":
		return "package-json", true
	case name == "go.mod":
		return "go-mod", true
	case name == "go.sum":
		return "go-sum", true
	case name == "tsconfig.json" || strings.HasPrefix(name, "tsconfig."):
		return "tsconfig", true
	case strings.HasPrefix(name, "vite.config."):
		return "vite", true
	case strings.HasPrefix(name, "tailwind.config."):
		return "tailwind", true
	case strings.HasPrefix(name, "postcss.config."):
		return "postcss", true
	case name == "cargo.toml":
		return "cargo", true
	case name == "dockerfile" || strings.HasSuffix(name, ".dockerfile"):
		return "dockerfile", true
	case name == "docker-compose.yml" || name == "docker-compose.yaml" || name == "compose.yml" || name == "compose.yaml":
		return "compose", true
	case name == ".gitignore":
		return "gitignore", true
	case name == "taskfile.yaml" || name == "taskfile.yml":
		return "taskfile", true
	case name == "makefile":
		return "makefile", true
	case name == "readme.md" || strings.HasSuffix(slash, "/readme.md"):
		return "readme", true
	case name == "license" || strings.HasPrefix(name, "license."):
		return "license", true
	case name == "pnpm-lock.yaml" || name == "yarn.lock" || name == "package-lock.json":
		return "lockfile", true
	default:
		return "", false
	}
}

func configPurpose(kind string) string {
	m := map[string]string{
		"package-json": "📦 Defines a JavaScript/TypeScript package: scripts, dependencies, metadata and tool configuration.",
		"go-mod":       "🐹 Defines the Go module name, Go version and module dependencies.",
		"go-sum":       "🔒 Stores verified checksums for Go module dependencies.",
		"tsconfig":     "📘 Configures the TypeScript compiler and path resolution.",
		"vite":         "⚡ Configures the Vite development server and frontend build pipeline.",
		"tailwind":     "🎨 Configures Tailwind CSS content scanning and design tokens.",
		"postcss":      "🧪 Configures PostCSS plugins used during CSS processing.",
		"cargo":        "🦀 Defines Rust package metadata and dependencies.",
		"dockerfile":   "🐳 Describes how to build a container image.",
		"compose":      "🐳 Defines multiple Docker services and their runtime configuration.",
		"gitignore":    "🙈 Lists files and folders Git should ignore.",
		"taskfile":     "✅ Defines Task commands for build, run, test and automation flows.",
		"makefile":     "🛠️ Defines Make targets for automation.",
		"readme":       "📖 Main human-facing project documentation.",
		"license":      "⚖️ Defines the legal license terms for the project.",
		"lockfile":     "🔒 Locks exact dependency versions for reproducible installs.",
	}
	return m[kind]
}

func configIcon(kind string) string {
	m := map[string]string{
		"package-json": "📦", "go-mod": "🐹", "go-sum": "🔒", "tsconfig": "📘",
		"vite": "⚡", "tailwind": "🎨", "postcss": "🧪", "cargo": "🦀",
		"dockerfile": "🐳", "compose": "🐳", "gitignore": "🙈", "taskfile": "✅",
		"makefile": "🛠️", "readme": "📖", "license": "⚖️", "lockfile": "🔒",
	}
	return m[kind]
}

func configSettings(kind string, content string) []string {
	switch kind {
	case "package-json":
		return packageJSONSettings(content)
	case "go-mod":
		return goModSettings(content)
	case "tsconfig":
		return tsconfigSettings(content)
	case "vite":
		return regexSettings(content, map[string]string{"plugins": `plugins\s*:\s*\[([^\]]*)\]`, "server": `server\s*:\s*\{([^}]*)\}`, "build": `build\s*:\s*\{([^}]*)\}`})
	case "tailwind":
		return regexSettings(content, map[string]string{"content": `content\s*:\s*\[([^\]]*)\]`, "theme": `theme\s*:\s*\{([^}]*)\}`})
	case "postcss":
		return regexSettings(content, map[string]string{"plugins": `plugins\s*:\s*(\[[^\]]*\]|\{[^}]*\})`})
	case "cargo":
		return cargoSettings(content)
	case "dockerfile":
		return dockerfileSettings(content)
	case "gitignore":
		return plainListSettings(content, "🙈 Ignored")
	case "taskfile":
		return taskfileSettings(content)
	case "makefile":
		return makefileSettings(content)
	default:
		return nil
	}
}

func packageJSONSettings(content string) []string {
	var pkg map[string]any
	if json.Unmarshal([]byte(content), &pkg) != nil {
		return nil
	}
	res := make([]string, 0)
	for _, k := range []string{"name", "version", "description", "type", "main", "module"} {
		if v, ok := pkg[k].(string); ok && v != "" {
			res = append(res, fmt.Sprintf("🔹 **%s:** `%s`", k, v))
		}
	}
	if scripts, ok := pkg["scripts"].(map[string]any); ok {
		res = append(res, "▶️ **Scripts:** "+strings.Join(sortedKeys(scripts), ", "))
	}
	for _, dk := range []string{"dependencies", "devDependencies", "peerDependencies"} {
		if deps, ok := pkg[dk].(map[string]any); ok && len(deps) > 0 {
			res = append(res, fmt.Sprintf("📦 **%s:** %s", dk, strings.Join(limitStrings(sortedKeys(deps), 12), ", ")))
		}
	}
	return res
}

func goModSettings(content string) []string {
	res := make([]string, 0)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "module "):
			res = append(res, "📦 **Module:** `"+strings.TrimSpace(strings.TrimPrefix(line, "module "))+"`")
		case strings.HasPrefix(line, "go "):
			res = append(res, "🐹 **Go version:** `"+strings.TrimSpace(strings.TrimPrefix(line, "go "))+"`")
		case strings.HasPrefix(line, "toolchain "):
			res = append(res, "🧰 **Toolchain:** `"+strings.TrimSpace(strings.TrimPrefix(line, "toolchain "))+"`")
		}
	}
	requires := regexp.MustCompile(`(?m)^\s*([\w./-]+)\s+v[\w.\-+]+`).FindAllStringSubmatch(content, -1)
	if len(requires) > 0 {
		deps := make([]string, 0, len(requires))
		for _, m := range requires {
			deps = append(deps, m[1])
		}
		res = append(res, "📦 **Requires:** "+strings.Join(limitStrings(deps, 12), ", "))
	}
	return res
}

func tsconfigSettings(content string) []string {
	var data map[string]any
	if json.Unmarshal([]byte(stripJSONComments(content)), &data) != nil {
		return nil
	}
	compiler, _ := data["compilerOptions"].(map[string]any)
	res := make([]string, 0)
	for _, k := range []string{"target", "module", "jsx", "moduleResolution", "baseUrl"} {
		if v, ok := compiler[k]; ok {
			res = append(res, fmt.Sprintf("📘 **%s:** `%v`", k, v))
		}
	}
	if strict, ok := compiler["strict"]; ok {
		res = append(res, fmt.Sprintf("🧪 **strict:** `%v`", strict))
	}
	if paths, ok := compiler["paths"].(map[string]any); ok && len(paths) > 0 {
		res = append(res, "🧭 **Path aliases:** "+strings.Join(sortedKeys(paths), ", "))
	}
	return res
}

func cargoSettings(content string) []string {
	res := make([]string, 0)
	for _, k := range []string{"name", "version", "description", "edition"} {
		if v := tomlValue(content, k); v != "" {
			res = append(res, fmt.Sprintf("🦀 **%s:** `%s`", k, v))
		}
	}
	deps := tomlSectionKeys(content, "dependencies")
	if len(deps) > 0 {
		res = append(res, "📦 **Dependencies:** "+strings.Join(limitStrings(deps, 12), ", "))
	}
	return res
}

func dockerfileSettings(content string) []string {
	res := make([]string, 0)
	fromRe := regexp.MustCompile(`(?mi)^FROM\s+([^\s]+)(?:\s+AS\s+(\S+))?`)
	for _, match := range fromRe.FindAllStringSubmatch(content, -1) {
		stage := ""
		if len(match) > 2 && match[2] != "" {
			stage = " as `" + match[2] + "`"
		}
		res = append(res, "🐳 **Base image:** `"+match[1]+"`"+stage)
	}
	for _, cmd := range []string{"RUN", "COPY", "CMD", "ENTRYPOINT", "EXPOSE"} {
		if c := len(regexp.MustCompile(`(?mi)^`+cmd+`\b`).FindAllString(content, -1)); c > 0 {
			res = append(res, fmt.Sprintf("🔧 **%s instructions:** %d", cmd, c))
		}
	}
	return res
}

func taskfileSettings(content string) []string {
	matches := regexp.MustCompile(`(?m)^\s{2}([A-Za-z0-9:_-]+):\s*$`).FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}
	tasks := make([]string, 0, len(matches))
	for _, match := range matches {
		tasks = append(tasks, match[1])
	}
	return []string{"✅ **Tasks:** " + strings.Join(limitStrings(tasks, 20), ", ")}
}

func makefileSettings(content string) []string {
	matches := regexp.MustCompile(`(?m)^([A-Za-z0-9_.-]+):`).FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, m[1])
	}
	return []string{"🛠️ **Targets:** " + strings.Join(limitStrings(names, 20), ", ")}
}

func regexSettings(content string, patterns map[string]string) []string {
	keys := make([]string, 0, len(patterns))
	for k := range patterns {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	res := make([]string, 0, len(keys))
	for _, k := range keys {
		m := regexp.MustCompile(patterns[k]).FindStringSubmatch(content)
		if len(m) > 1 {
			res = append(res, fmt.Sprintf("⚙️ **%s:** `%s`", k, truncate(compactWhitespace(m[1]), 160)))
		}
	}
	return res
}

func plainListSettings(content string, label string) []string {
	items := make([]string, 0)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		items = append(items, "`"+line+"`")
	}
	if len(items) == 0 {
		return nil
	}
	return []string{label + ": " + strings.Join(limitStrings(items, 20), ", ")}
}

func isAssetFile(file *model.File) bool {
	switch file.Lang {
	case model.LangImage, model.LangAudio, model.LangVideo, model.LangPDF, model.LangEPUB:
		return true
	default:
		return false
	}
}

func langIcon(lang string) string {
	m := map[string]string{
		"go": "🐹", "javascript": "📜", "typescript": "📘", "python": "🐍", "rust": "🦀",
		"css": "🎨", "json": "📋", "markdown": "📝", "image": "🖼️", "audio": "🎵",
		"video": "🎬", "pdf": "📕", "epub": "📖", "unknown": "📄",
	}
	if icon, ok := m[strings.ToLower(lang)]; ok {
		return icon
	}
	return "📄"
}

func exportIcon(kind string) string {
	m := map[string]string{
		"function": "🔧", "method": "⚙️", "class": "🏛️", "interface": "🔌", "type": "🏗️",
		"struct": "🧱", "variable": "📋", "var": "📋", "const": "🔒", "export": "📤", "commonjs": "📦",
	}
	if icon, ok := m[strings.ToLower(kind)]; ok {
		return icon
	}
	return "📄"
}

func formatSizeBytes(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(size)/1024/1024)
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func limitStrings(values []string, limit int) []string {
	if len(values) <= limit {
		return values
	}
	r := append([]string{}, values[:limit]...)
	r = append(r, fmt.Sprintf("… +%d more", len(values)-limit))
	return r
}

func tomlValue(content string, key string) string {
	re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `\s*=\s*"?([^"\n]+)"?`)
	m := re.FindStringSubmatch(content)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

func tomlSectionKeys(content string, section string) []string {
	re := regexp.MustCompile(`(?ms)^\[` + regexp.QuoteMeta(section) + `\]\s*(.*?)(?:\n\[|\z)`)
	m := re.FindStringSubmatch(content)
	if len(m) < 2 {
		return nil
	}
	keys := make([]string, 0)
	for _, line := range strings.Split(m[1], "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		keys = append(keys, strings.TrimSpace(strings.Split(line, "=")[0]))
	}
	sort.Strings(keys)
	return keys
}

func stripJSONComments(content string) string {
	l := regexp.MustCompile(`(?m)//.*$`)
	b := regexp.MustCompile(`(?s)/\*.*?\*/`)
	return b.ReplaceAllString(l.ReplaceAllString(content, ""), "")
}

func compactWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "…"
}
