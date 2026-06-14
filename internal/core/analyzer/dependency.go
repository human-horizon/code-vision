package analyzer

import (
	"path/filepath"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// DependencyAnalyzer builds dependency graph
type DependencyAnalyzer struct{}

// NewDependencyAnalyzer creates new dependency analyzer
func NewDependencyAnalyzer() *DependencyAnalyzer {
	return &DependencyAnalyzer{}
}

// Name returns analyzer name
func (a *DependencyAnalyzer) Name() string {
	return "dependency"
}

// Analyze builds dependency graph
func (a *DependencyAnalyzer) Analyze(project *model.Project) (*model.Analysis, error) {
	graph := &model.Graph{
		Nodes: make(map[string]*model.GraphNode),
		Edges: []*model.GraphEdge{},
	}

	for _, file := range project.Files {
		nodeID := getNodeID(file.Path, project.Root)
		graph.Nodes[nodeID] = &model.GraphNode{
			ID:    nodeID,
			Label: file.Path,
			Type:  model.NodeFile,
			Data:  file,
		}
	}

	maxDepth := 0
	for _, file := range project.Files {
		sourceID := getNodeID(file.Path, project.Root)
		for _, imp := range file.Imports {
			targetPath := resolveImport(imp.From, file.Path, project.Root)
			if targetPath == "" {
				continue
			}
			targetID := getNodeID(targetPath, project.Root)
			if _, exists := graph.Nodes[targetID]; !exists {
				graph.Nodes[targetID] = &model.GraphNode{
					ID:    targetID,
					Label: targetPath,
					Type:  model.NodeFile,
				}
			}
			graph.Edges = append(graph.Edges, &model.GraphEdge{
				From:  sourceID,
				To:    targetID,
				Kind:  string(imp.Kind),
				Label: imp.To,
			})
		}
	}

	maxDepth = calculateMaxDepth(graph)
	project.Graph = graph

	return &model.Analysis{
		Project: project,
		Metrics: &model.AnalysisMetrics{MaxDepth: maxDepth},
	}, nil
}

func getNodeID(path, root string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}

func resolveImport(importPath, currentFile, root string) string {
	if strings.HasPrefix(importPath, ".") {
		dir := filepath.Dir(currentFile)
		fullPath := filepath.Join(dir, importPath)
		return fullPath
	}
	return ""
}

func calculateMaxDepth(graph *model.Graph) int {
	if len(graph.Nodes) == 0 {
		return 0
	}
	adj := make(map[string][]string)
	for _, edge := range graph.Edges {
		adj[edge.From] = append(adj[edge.From], edge.To)
	}

	maxDepth := 0
	visited := make(map[string]bool)

	var bfs func(node string, depth int)
	bfs = func(node string, depth int) {
		if visited[node] {
			return
		}
		visited[node] = true
		if depth > maxDepth {
			maxDepth = depth
		}
		for _, neighbor := range adj[node] {
			bfs(neighbor, depth+1)
		}
	}

	for nodeID := range graph.Nodes {
		if !visited[nodeID] {
			bfs(nodeID, 0)
		}
	}

	return maxDepth
}

// FindCircularDeps finds circular dependencies
func FindCircularDeps(graph *model.Graph) [][]string {
	var cycles [][]string
	visited := make(map[string]bool)
	path := []string{}

	var dfs func(node string)
	dfs = func(node string) {
		if visited[node] {
			for i, n := range path {
				if n == node {
					cycle := make([]string, len(path)-i)
					copy(cycle, path[i:])
					cycles = append(cycles, cycle)
					break
				}
			}
			return
		}
		visited[node] = true
		path = append(path, node)
		for _, edge := range graph.Edges {
			if edge.From == node {
				dfs(edge.To)
			}
		}
		path = path[:len(path)-1]
	}

	for nodeID := range graph.Nodes {
		if !visited[nodeID] {
			dfs(nodeID)
		}
	}
	return cycles
}
