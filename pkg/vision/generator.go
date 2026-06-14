package vision

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

const OutputDir = "code-vision"

type RenderMode string

const (
	RenderModeMarkdown RenderMode = "md"
	RenderModeHTML     RenderMode = "html"
	RenderModeAll      RenderMode = "all"
)

type RenderOptions struct {
	OutDir string
	Mode   RenderMode
}

func DefaultRenderOptions(projectRoot string) RenderOptions {
	return RenderOptions{
		OutDir: OutputDir,
		Mode:   RenderModeMarkdown,
	}
}

func NormalizeRenderOptions(projectRoot string, opts RenderOptions) (RenderOptions, error) {
	if opts.OutDir == "" {
		opts.OutDir = OutputDir
	}
	if opts.Mode == "" {
		opts.Mode = RenderModeMarkdown
	}
	if opts.Mode != RenderModeMarkdown && opts.Mode != RenderModeHTML && opts.Mode != RenderModeAll {
		return opts, fmt.Errorf("unsupported mode %q", opts.Mode)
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

// GenerateReports performs a full clean generation of Vision output.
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

// UpdateReports updates Vision output without cleaning existing files.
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

func writeReports(project *model.Project, opts RenderOptions, cleanFiles bool) error {
	if err := os.MkdirAll(opts.OutDir, 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	if opts.Mode == RenderModeMarkdown || opts.Mode == RenderModeAll {
		if err := writeMarkdownReports(project, opts.OutDir, cleanFiles); err != nil {
			return err
		}
	}
	if opts.Mode == RenderModeHTML || opts.Mode == RenderModeAll {
		if err := writeHTMLReports(project, opts.OutDir, cleanFiles); err != nil {
			return err
		}
	}

	return nil
}

func writeMarkdownReports(project *model.Project, outDir string, cleanFiles bool) error {
	if err := os.WriteFile(filepath.Join(outDir, "README.md"), []byte(genReadme(project)), 0644); err != nil {
		return fmt.Errorf("write README.md: %w", err)
	}
	fmt.Printf("Generated: %s\n", filepath.Join(outDir, "README.md"))

	if cleanFiles {
		return GenerateFileDescriptionsTo(project, outDir)
	}
	return UpdateFileDescriptionsTo(project, outDir)
}

func writeHTMLReports(project *model.Project, outDir string, clean bool) error {
	htmlDir := filepath.Join(outDir, "html")
	if clean {
		if err := os.RemoveAll(htmlDir); err != nil {
			return fmt.Errorf("clean html dir: %w", err)
		}
	}
	filesDir := filepath.Join(htmlDir, "files")
	if err := os.MkdirAll(filesDir, 0755); err != nil {
		return fmt.Errorf("create html files dir: %w", err)
	}

	for _, file := range project.Files {
		base := filepath.Base(file.Path)
		if skipPatterns[base] {
			continue
		}
		relPath, err := filepath.Rel(project.Root, file.Path)
		if err != nil || strings.HasPrefix(relPath, "..") || relPath == "." {
			continue
		}
		pagePath := filepath.Join(filesDir, relPath+".html")
		if err := os.MkdirAll(filepath.Dir(pagePath), 0755); err != nil {
			return fmt.Errorf("create html file dir: %w", err)
		}
		pageAbs, err := filepath.Abs(pagePath)
		if err != nil {
			pageAbs = pagePath
		}
		sourceLink := relLink(pageAbs, file.Path)
		content := describeFile(&file, relPath, sourceLink)
		if err := os.WriteFile(pagePath, []byte(renderFileHTML(project, relPath, content)), 0644); err != nil {
			return fmt.Errorf("write html file page: %w", err)
		}
	}

	indexPath := filepath.Join(htmlDir, "index.html")
	if err := os.WriteFile(indexPath, []byte(renderIndexHTML(project)), 0644); err != nil {
		return fmt.Errorf("write html index: %w", err)
	}
	fmt.Printf("Generated: %s\n", indexPath)
	return nil
}

func renderIndexHTML(project *model.Project) string {
	var items strings.Builder
	for _, file := range project.Files {
		relPath, err := filepath.Rel(project.Root, file.Path)
		if err != nil || strings.HasPrefix(relPath, "..") || relPath == "." {
			continue
		}
		link := filepath.ToSlash(filepath.Join("files", relPath+".html"))
		items.WriteString(fmt.Sprintf(`<li><a href="%s">%s %s</a></li>`, html.EscapeString(link), html.EscapeString(langIcon(string(file.Lang))), html.EscapeString(filepath.ToSlash(relPath))))
		items.WriteString("\n")
	}
	body := fmt.Sprintf(`<h1>🧭 %s</h1><p>Generated by Vision.</p><ul>%s</ul>`, html.EscapeString(project.Name), items.String())
	return htmlPage(project.Name+" - Vision", body)
}

func renderFileHTML(project *model.Project, relPath string, markdown string) string {
	backLink := htmlBackLink(relPath)
	body := fmt.Sprintf(`<p><a href="%s">← Back to index</a></p><pre>%s</pre>`, html.EscapeString(backLink), html.EscapeString(markdown))
	return htmlPage(relPath+" - Vision", body)
}

func htmlBackLink(relPath string) string {
	dir := filepath.ToSlash(filepath.Dir(relPath))
	depth := 1
	if dir != "." {
		depth += len(strings.Split(dir, "/"))
	}
	return strings.Repeat("../", depth) + "index.html"
}

func htmlPage(title string, body string) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<style>
body{margin:0;padding:32px;background:#0d1117;color:#e6edf3;font:15px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;max-width:1100px;margin-inline:auto}
a{color:#58a6ff;text-decoration:none}a:hover{text-decoration:underline}ul{list-style:none;padding:0}li{padding:6px 0;border-bottom:1px solid #30363d}pre{white-space:pre-wrap;background:#161b22;border:1px solid #30363d;border-radius:12px;padding:20px;overflow:auto}
</style>
</head>
<body>%s</body>
</html>
`, html.EscapeString(title), body)
}

func genReadme(p *model.Project) string {
	desc := detectDescription(p)
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# 🧭 %s\n\n", p.Name))
	if desc != "" {
		b.WriteString(fmt.Sprintf("> %s\n\n", desc))
	}
	b.WriteString("Generated by Vision.\n\n")
	b.WriteString(fmt.Sprintf("- 📄 **Files:** %d\n", p.Meta.TotalFiles))
	b.WriteString(fmt.Sprintf("- 📏 **Lines of Code:** %d\n", p.Meta.TotalLOC))
	b.WriteString(fmt.Sprintf("- 🧩 **Modules:** %d\n", len(p.Modules)))
	b.WriteString("\n## 📚 File Descriptions\n\n")
	b.WriteString("- 📁 **files/** — markdown description for every project file.\n")
	return b.String()
}

func detectDescription(p *model.Project) string {
	readmePath := filepath.Join(p.Root, "README.md")
	if data, err := os.ReadFile(readmePath); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if len(line) > 20 && len(line) < 200 {
				return line
			}
		}
	}

	pkgPath := filepath.Join(p.Root, "package.json")
	if data, err := os.ReadFile(pkgPath); err == nil {
		var pkg struct {
			Description string `json:"description"`
		}
		if json.Unmarshal(data, &pkg) == nil && pkg.Description != "" {
			return pkg.Description
		}
	}

	cargoPath := filepath.Join(p.Root, "Cargo.toml")
	if data, err := os.ReadFile(cargoPath); err == nil {
		if value := tomlValue(string(data), "description"); value != "" {
			return value
		}
	}

	return ""
}

var skipPatterns = map[string]bool{
	".DS_Store": true,
	"Thumbs.db": true,
	".gitkeep":  true,
}

// GenerateFileDescriptions creates vision/files/ with a clean full regeneration.
func GenerateFileDescriptions(project *model.Project, path string) error {
	return GenerateFileDescriptionsTo(project, filepath.Join(path, OutputDir))
}

func GenerateFileDescriptionsTo(project *model.Project, outDir string) error {
	filesDir := filepath.Join(outDir, "files")
	if err := os.RemoveAll(filesDir); err != nil {
		return fmt.Errorf("clean files dir: %w", err)
	}
	return writeFileDescriptions(project, filesDir)
}

// UpdateFileDescriptions incrementally updates vision/files/ without cleaning.
func UpdateFileDescriptions(project *model.Project, path string) error {
	return UpdateFileDescriptionsTo(project, filepath.Join(path, OutputDir))
}

func UpdateFileDescriptionsTo(project *model.Project, outDir string) error {
	return writeFileDescriptions(project, filepath.Join(outDir, "files"))
}

func writeFileDescriptions(project *model.Project, outDir string) error {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("create files dir: %w", err)
	}

	for _, file := range project.Files {
		base := filepath.Base(file.Path)
		if skipPatterns[base] {
			continue
		}

		relPath, err := filepath.Rel(project.Root, file.Path)
		if err != nil || strings.HasPrefix(relPath, "..") || relPath == "." {
			continue
		}
		if strings.HasPrefix(filepath.ToSlash(relPath), OutputDir+"/") {
			continue
		}

		mdPath := filepath.Join(outDir, relPath+".md")
		if err := os.MkdirAll(filepath.Dir(mdPath), 0755); err != nil {
			return fmt.Errorf("create dir for %s: %w", mdPath, err)
		}

		mdPathAbs, err := filepath.Abs(mdPath)
		if err != nil {
			mdPathAbs = mdPath
		}
		sourceLink := relLink(mdPathAbs, file.Path)
		content := describeFile(&file, relPath, sourceLink)
		if err := os.WriteFile(mdPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("write %s: %w", mdPath, err)
		}
	}

	return nil
}

func relLink(mdPath, sourcePath string) string {
	rel, err := filepath.Rel(filepath.Dir(mdPath), sourcePath)
	if err != nil {
		return filepath.ToSlash(sourcePath)
	}
	return filepath.ToSlash(rel)
}

func describeFile(file *model.File, relPath string, sourceLink string) string {
	content, _ := os.ReadFile(file.Path)
	if config, ok := describeConfigFile(file, string(content), relPath, sourceLink); ok {
		return config
	}
	if isAssetFile(file) {
		return describeAssetFile(file, relPath, sourceLink)
	}
	return describeCodeFile(file, relPath, sourceLink)
}

func describeCodeFile(file *model.File, relPath string, sourceLink string) string {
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
			b.WriteString(formatOutlineItem(item))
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
				line = fmt.Sprintf(" _(line %d)_", imp.Line)
			}
			b.WriteString(fmt.Sprintf("- 📦 `%s`%s\n", name, line))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func formatOutlineItem(item model.Export) string {
	var b strings.Builder
	icon := exportIcon(item.Kind)
	line := ""
	if item.Line > 0 {
		line = fmt.Sprintf(" _(line %d)_", item.Line)
	}
	b.WriteString(fmt.Sprintf("- %s **`%s`** — %s%s\n", icon, item.Name, item.Kind, line))
	if item.Signature != "" {
		b.WriteString("\n")
		b.WriteString("  ```\n")
		b.WriteString(indentBlock(item.Signature, "  "))
		b.WriteString("\n  ```\n")
	}
	if item.Doc != "" {
		b.WriteString("\n")
		b.WriteString(indentBlock("💬 "+item.Doc, "  "))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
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
		for _, setting := range settings {
			b.WriteString("- " + setting + "\n")
		}
		b.WriteString("\n")
	}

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
	purposes := map[string]string{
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
	return purposes[kind]
}

func configIcon(kind string) string {
	icons := map[string]string{
		"package-json": "📦",
		"go-mod":       "🐹",
		"go-sum":       "🔒",
		"tsconfig":     "📘",
		"vite":         "⚡",
		"tailwind":     "🎨",
		"postcss":      "🧪",
		"cargo":        "🦀",
		"dockerfile":   "🐳",
		"compose":      "🐳",
		"gitignore":    "🙈",
		"taskfile":     "✅",
		"makefile":     "🛠️",
		"readme":       "📖",
		"license":      "⚖️",
		"lockfile":     "🔒",
	}
	return icons[kind]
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
	settings := make([]string, 0)
	for _, key := range []string{"name", "version", "description", "type", "main", "module"} {
		if value, ok := pkg[key].(string); ok && value != "" {
			settings = append(settings, fmt.Sprintf("🔹 **%s:** `%s`", key, value))
		}
	}
	if scripts, ok := pkg["scripts"].(map[string]any); ok {
		settings = append(settings, fmt.Sprintf("▶️ **Scripts:** %s", strings.Join(sortedKeys(scripts), ", ")))
	}
	for _, depKey := range []string{"dependencies", "devDependencies", "peerDependencies"} {
		if deps, ok := pkg[depKey].(map[string]any); ok && len(deps) > 0 {
			settings = append(settings, fmt.Sprintf("📦 **%s:** %s", depKey, strings.Join(limitStrings(sortedKeys(deps), 12), ", ")))
		}
	}
	return settings
}

func goModSettings(content string) []string {
	settings := make([]string, 0)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "module "):
			settings = append(settings, "📦 **Module:** `"+strings.TrimSpace(strings.TrimPrefix(line, "module "))+"`")
		case strings.HasPrefix(line, "go "):
			settings = append(settings, "🐹 **Go version:** `"+strings.TrimSpace(strings.TrimPrefix(line, "go "))+"`")
		case strings.HasPrefix(line, "toolchain "):
			settings = append(settings, "🧰 **Toolchain:** `"+strings.TrimSpace(strings.TrimPrefix(line, "toolchain "))+"`")
		}
	}
	requires := regexp.MustCompile(`(?m)^\s*([\w./-]+)\s+v[\w.\-+]+`).FindAllStringSubmatch(content, -1)
	if len(requires) > 0 {
		deps := make([]string, 0, len(requires))
		for _, match := range requires {
			deps = append(deps, match[1])
		}
		settings = append(settings, "📦 **Requires:** "+strings.Join(limitStrings(deps, 12), ", "))
	}
	return settings
}

func tsconfigSettings(content string) []string {
	var data map[string]any
	if json.Unmarshal([]byte(stripJSONComments(content)), &data) != nil {
		return nil
	}
	compiler, _ := data["compilerOptions"].(map[string]any)
	settings := make([]string, 0)
	for _, key := range []string{"target", "module", "jsx", "moduleResolution", "baseUrl"} {
		if value, ok := compiler[key]; ok {
			settings = append(settings, fmt.Sprintf("📘 **%s:** `%v`", key, value))
		}
	}
	if strict, ok := compiler["strict"]; ok {
		settings = append(settings, fmt.Sprintf("🧪 **strict:** `%v`", strict))
	}
	if paths, ok := compiler["paths"].(map[string]any); ok && len(paths) > 0 {
		settings = append(settings, "🧭 **Path aliases:** "+strings.Join(sortedKeys(paths), ", "))
	}
	return settings
}

func cargoSettings(content string) []string {
	settings := make([]string, 0)
	for _, key := range []string{"name", "version", "description", "edition"} {
		if value := tomlValue(content, key); value != "" {
			settings = append(settings, fmt.Sprintf("🦀 **%s:** `%s`", key, value))
		}
	}
	deps := tomlSectionKeys(content, "dependencies")
	if len(deps) > 0 {
		settings = append(settings, "📦 **Dependencies:** "+strings.Join(limitStrings(deps, 12), ", "))
	}
	return settings
}

func dockerfileSettings(content string) []string {
	settings := make([]string, 0)
	fromRe := regexp.MustCompile(`(?mi)^FROM\s+([^\s]+)(?:\s+AS\s+(\S+))?`)
	for _, match := range fromRe.FindAllStringSubmatch(content, -1) {
		stage := ""
		if len(match) > 2 && match[2] != "" {
			stage = " as `" + match[2] + "`"
		}
		settings = append(settings, "🐳 **Base image:** `"+match[1]+"`"+stage)
	}
	for _, cmd := range []string{"RUN", "COPY", "CMD", "ENTRYPOINT", "EXPOSE"} {
		count := len(regexp.MustCompile(`(?mi)^`+cmd+`\b`).FindAllString(content, -1))
		if count > 0 {
			settings = append(settings, fmt.Sprintf("🔧 **%s instructions:** %d", cmd, count))
		}
	}
	return settings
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
	targets := make([]string, 0, len(matches))
	for _, match := range matches {
		targets = append(targets, match[1])
	}
	if len(targets) == 0 {
		return nil
	}
	return []string{"🛠️ **Targets:** " + strings.Join(limitStrings(targets, 20), ", ")}
}

func regexSettings(content string, patterns map[string]string) []string {
	keys := make([]string, 0, len(patterns))
	for key := range patterns {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	settings := make([]string, 0, len(keys))
	for _, key := range keys {
		match := regexp.MustCompile(patterns[key]).FindStringSubmatch(content)
		if len(match) > 1 {
			settings = append(settings, fmt.Sprintf("⚙️ **%s:** `%s`", key, truncate(compactWhitespace(match[1]), 160)))
		}
	}
	return settings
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
	icons := map[string]string{
		"go": "🐹", "javascript": "📜", "typescript": "📘", "python": "🐍", "rust": "🦀",
		"css": "🎨", "json": "📋", "markdown": "📝", "image": "🖼️", "audio": "🎵",
		"video": "🎬", "pdf": "📕", "epub": "📖", "unknown": "📄",
	}
	if icon, ok := icons[strings.ToLower(lang)]; ok {
		return icon
	}
	return "📄"
}

func exportIcon(kind string) string {
	icons := map[string]string{
		"function": "🔧", "method": "⚙️", "class": "🏛️", "interface": "🔌", "type": "🏗️",
		"struct": "🧱", "variable": "📋", "var": "📋", "const": "🔒", "export": "📤", "commonjs": "📦",
	}
	if icon, ok := icons[strings.ToLower(kind)]; ok {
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

func indentBlock(value string, prefix string) string {
	lines := strings.Split(strings.TrimSpace(value), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func limitStrings(values []string, limit int) []string {
	if len(values) <= limit {
		return values
	}
	result := append([]string{}, values[:limit]...)
	result = append(result, fmt.Sprintf("… +%d more", len(values)-limit))
	return result
}

func tomlValue(content string, key string) string {
	re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `\s*=\s*"?([^"\n]+)"?`)
	match := re.FindStringSubmatch(content)
	if len(match) < 2 {
		return ""
	}
	return strings.TrimSpace(match[1])
}

func tomlSectionKeys(content string, section string) []string {
	sectionRe := regexp.MustCompile(`(?ms)^\[` + regexp.QuoteMeta(section) + `\]\s*(.*?)(?:\n\[|\z)`)
	match := sectionRe.FindStringSubmatch(content)
	if len(match) < 2 {
		return nil
	}
	keys := make([]string, 0)
	for _, line := range strings.Split(match[1], "\n") {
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
	lineComment := regexp.MustCompile(`(?m)//.*$`)
	blockComment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	return blockComment.ReplaceAllString(lineComment.ReplaceAllString(content, ""), "")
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
