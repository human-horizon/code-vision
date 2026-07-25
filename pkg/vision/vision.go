package vision

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/human-horizon/code-vision/internal/core/analyzer"
	"github.com/human-horizon/code-vision/internal/core/model"
	"github.com/human-horizon/code-vision/internal/core/parser"
)

type Options struct {
	Depth    int
	Exclude  []string
	Language string
}

func DefaultOptions() *Options {
	return &Options{
		Depth:   10,
		Exclude: []string{".git", "node_modules", "vendor", ".venv", ".opencode", "target", "dist", "build", OutputDir},
	}
}

func OptionsExcludingOutput(projectRoot string, outDir string) *Options {
	opts := DefaultOptions()
	absRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return opts
	}
	absOut, err := filepath.Abs(outDir)
	if err != nil {
		return opts
	}
	rel, err := filepath.Rel(absRoot, absOut)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return opts
	}
	opts.Exclude = append(opts.Exclude, filepath.ToSlash(rel))
	return opts
}

func Analyze(path string, opts *Options) (*model.Project, error) {
	if opts == nil {
		opts = DefaultOptions()
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("stat path: %w", err)
	}
	_ = info

	name := filepath.Base(absPath)
	if name == "." || name == "/" {
		name = "project"
	}

	project := &model.Project{
		Root: absPath,
		Name: name,
		Meta: model.ProjectMeta{
			AnalyzedAt: time.Now().Format(time.RFC3339),
		},
	}

	registry := parser.DefaultRegistry()
	treeParser := parser.NewTreeParser(registry)
	treeParser.SetExclude(opts.Exclude)
	tree, err := treeParser.BuildTree(absPath)
	if err != nil {
		return nil, fmt.Errorf("build tree: %w", err)
	}
	project.Tree = tree

	nodes := parser.FlattenTree(tree)
	for _, node := range nodes {
		if node.File != nil {
			node.File.RelPath, _ = filepath.Rel(absPath, node.File.Path)
			project.Files = append(project.Files, *node.File)
		}
	}

	aRegistry := analyzer.DefaultRegistry()
	analysis, err := aRegistry.RunAll(project)
	if err != nil {
		return nil, fmt.Errorf("run analyzers: %w", err)
	}

	return analysis.Project, nil
}

func BuildGraph(p *model.Project) (*model.Graph, error) {
	r := analyzer.DefaultRegistry()
	dep, ok := r.Get("dependency")
	if !ok {
		return nil, fmt.Errorf("dependency analyzer not found")
	}
	result, err := dep.Analyze(p)
	if err != nil {
		return nil, err
	}
	return result.Project.Graph, nil
}

func GetTree(p *model.Project) *model.TreeNode {
	return p.Tree
}

func GetMetrics(p *model.Project) *model.AnalysisMetrics {
	r := analyzer.DefaultRegistry()
	m, ok := r.Get("metrics")
	if !ok {
		return nil
	}
	result, err := m.Analyze(p)
	if err != nil {
		return nil
	}
	return result.Metrics
}

func GetSummary(p *model.Project) string {
	m := GetMetrics(p)
	if m == nil {
		return "No metrics available"
	}
	return fmt.Sprintf(
		"Project: %s\nFiles: %d\nLOC: %d\nMain Language: %s\nAvg Complexity: %.1f",
		p.Name, m.TotalFiles, m.TotalLOC, p.Meta.MainLanguage, m.CyclomaticAvg,
	)
}
