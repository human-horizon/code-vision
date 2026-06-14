package views

import (
	"fmt"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/human-horizon/code-vision/internal/core/model"
	"github.com/human-horizon/code-vision/pkg/vision"
)

// View types
type ViewType string

const (
	ViewTree   ViewType = "tree"
	ViewGraph  ViewType = "graph"
	ViewTable  ViewType = "table"
	ViewDetail ViewType = "detail"
)

// App represents the main application state
type App struct {
	path     string
	project  *model.Project
	view     ViewType
	selected int
	expanded map[string]bool
	width    int
	height   int
	err      error
}

// NewApp creates a new application
func NewApp(path string) *App {
	return &App{
		path:     path,
		view:     ViewTree,
		expanded: make(map[string]bool),
	}
}

// Init initializes the application
func (a *App) Init() tea.Cmd {
	// Load project in background
	return func() tea.Msg {
		project, err := vision.Analyze(a.path, nil)
		if err != nil {
			return fmt.Errorf("failed to analyze: %w", err)
		}
		return project
	}
}

// Update handles messages
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case *model.Project:
		a.project = msg

	case error:
		a.err = msg

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit

		case "tab":
			a.nextView()

		case "up", "k":
			if a.selected > 0 {
				a.selected--
			}

		case "down", "j":
			a.selected++

		case "enter", "right":
			if a.project != nil && a.project.Tree != nil {
				node := a.getNodeAtIndex(a.project.Tree, a.selected)
				if node != nil && node.IsDir {
					a.expanded[node.Path] = !a.expanded[node.Path]
				}
			}

		case "1":
			a.view = ViewTree
		case "2":
			a.view = ViewGraph
		case "3":
			a.view = ViewTable
		}
	}

	return a, nil
}

// View returns the view string
func (a *App) View() string {
	if a.err != nil {
		return errorStyle.Render("Error: " + a.err.Error())
	}

	if a.project == nil {
		return loadingStyle.Render("Loading project...")
	}

	s := a.header()

	switch a.view {
	case ViewTree:
		s += a.treeView()
	case ViewGraph:
		s += a.graphView()
	case ViewTable:
		s += a.tableView()
	}

	s += a.footer()

	return s
}

// header renders the header
func (a *App) header() string {
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		titleStyle.Render("📁 Vision"),
		helpStyle.Render(fmt.Sprintf(" [%s]", a.project.Name)),
	) + "\n" +
		borderStyle.Render("") + "\n"
}

// treeView renders the file tree
func (a *App) treeView() string {
	if a.project.Tree == nil {
		return "No tree available"
	}

	var lines []string
	a.renderTreeNode(a.project.Tree, 0, &lines, true)
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderTreeNode renders a single tree node
func (a *App) renderTreeNode(node *model.TreeNode, depth int, lines *[]string, root bool) {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  │"
	}

	prefix := "  ├─"
	if root {
		indent = ""
		prefix = "  "
	}

	isExpanded := a.expanded[node.Path]
	children := node.Children

	if node.IsDir {
		expandIcon := "▶"
		if isExpanded {
			expandIcon = "▼"
		}
		if len(children) == 0 {
			expandIcon = " "
		}

		*lines = append(*lines, fmt.Sprintf("%s%s %s📁 %s/", indent, prefix, expandIcon, node.Name))
	} else {
		icon := getFileIcon(node)
		*lines = append(*lines, fmt.Sprintf("%s%s %s %s", indent, prefix, icon, node.Name))
	}

	if node.IsDir && isExpanded {
		for _, child := range children {
			a.renderTreeNode(child, depth+1, lines, false)
		}
	}
}

// graphView renders the dependency graph
func (a *App) graphView() string {
	if a.project.Graph == nil {
		return "No graph available"
	}

	var lines []string
	lines = append(lines, "Dependency Graph (ASCII):")
	lines = append(lines, "")

	// Simple ASCII representation
	nodeMap := make(map[string]int)
	i := 0
	for id := range a.project.Graph.Nodes {
		nodeMap[id] = i
		lines = append(lines, fmt.Sprintf("  [%d] %s", i, id))
		i++
	}

	lines = append(lines, "")
	lines = append(lines, "Edges:")

	for _, edge := range a.project.Graph.Edges {
		from := nodeMap[edge.From]
		to := nodeMap[edge.To]
		lines = append(lines, fmt.Sprintf("  [%d] ──▶ [%d] (%s)", from, to, edge.Kind))
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// tableView renders the metrics table
func (a *App) tableView() string {
	m := vision.GetMetrics(a.project)
	if m == nil {
		return "No metrics available"
	}

	lines := []string{
		"Project Metrics:",
		"",
		fmt.Sprintf("  Total Files:     %d", m.TotalFiles),
		fmt.Sprintf("  Total LOC:       %d", m.TotalLOC),
		fmt.Sprintf("  Total Imports:   %d", m.TotalImports),
		fmt.Sprintf("  Total Modules:   %d", len(a.project.Modules)),
		fmt.Sprintf("  Max Depth:       %d", m.MaxDepth),
		fmt.Sprintf("  Avg Complexity:  %.1f", m.CyclomaticAvg),
	}

	if len(m.Hotspots) > 0 {
		lines = append(lines, "", "Hotspots (high complexity):")
		for _, path := range m.Hotspots {
			lines = append(lines, fmt.Sprintf("  ⚠ %s", path))
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// footer renders the footer
func (a *App) footer() string {
	viewNames := map[ViewType]string{
		ViewTree:  "Tree",
		ViewGraph: "Graph",
		ViewTable: "Table",
	}

	return borderStyle.Render("") + "\n" +
		helpStyle.Render(fmt.Sprintf(
			"Current: %s | [1] Tree [2] Graph [3] Table | ↑↓ Navigate | Enter Expand | Tab Switch | q Quit",
			viewNames[a.view],
		))
}

// nextView cycles to the next view
func (a *App) nextView() {
	switch a.view {
	case ViewTree:
		a.view = ViewGraph
	case ViewGraph:
		a.view = ViewTable
	case ViewTable:
		a.view = ViewTree
	}
}

// getNodeAtIndex gets node at flat index
func (a *App) getNodeAtIndex(node *model.TreeNode, index int) *model.TreeNode {
	if node == nil {
		return nil
	}

	count := 0
	var find func(*model.TreeNode, int) *model.TreeNode
	find = func(n *model.TreeNode, i int) *model.TreeNode {
		if n == nil {
			return nil
		}
		if i == count {
			return n
		}
		count++

		for _, child := range n.Children {
			if result := find(child, i); result != nil {
				return result
			}
		}
		return nil
	}

	return find(node, index)
}

// Styles
var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	borderStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).MarginTop(1)
	loadingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("204"))
)

func getFileIcon(node *model.TreeNode) string {
	if node == nil || node.File == nil {
		return "📄"
	}

	switch node.File.Lang {
	case model.LangGo:
		return "🐹"
	case model.LangJavaScript:
		return "📜"
	case model.LangTypeScript:
		return "📘"
	case model.LangPython:
		return "🐍"
	case model.LangRust:
		return "🦀"
	case model.LangImage:
		return "🖼️"
	case model.LangAudio:
		return "🎵"
	case model.LangVideo:
		return "🎬"
	case model.LangPDF:
		return "📕"
	case model.LangEPUB:
		return "📖"
	default:
		return "📄"
	}
}
