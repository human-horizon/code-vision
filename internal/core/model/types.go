package model

// Language represents programming language
type Language string

const (
	LangGo         Language = "go"
	LangJavaScript Language = "javascript"
	LangTypeScript Language = "typescript"
	LangPython     Language = "python"
	LangRust       Language = "rust"
	LangCSS        Language = "css"
	LangC          Language = "c"
	LangJSON       Language = "json"
	LangMarkdown   Language = "markdown"
	LangImage      Language = "image"
	LangAudio      Language = "audio"
	LangVideo      Language = "video"
	LangPDF        Language = "pdf"
	LangEPUB       Language = "epub"
	LangUnknown    Language = "unknown"
)

// ImportKind describes how import is used
type ImportKind string

const (
	ImportDirect  ImportKind = "direct"
	ImportType    ImportKind = "type"
	ImportDynamic ImportKind = "dynamic"
)

// Import represents a dependency import
type Import struct {
	From string     // source module/package
	To   string     // imported name
	Kind ImportKind // kind of import
	Line int        // line number
}

// Parameter represents a function/method parameter
type Parameter struct {
	Name string // parameter name
	Type string // parameter type
}

// SignatureInfo represents a parsed function/method signature
type SignatureInfo struct {
	Name    string      // function/method name
	Params  []Parameter // parameters
	Returns []string    // return types
}

// Export represents exported item
type Export struct {
	Name            string         // exported name
	Kind            string         // function, type, variable, const, method, interface, struct
	Line            int            // line number
	StartLine       int            // start line of source range
	EndLine         int            // end line of source range
	Signature       string         // full signature (e.g. func main(), type Config struct)
	ParsedSignature *SignatureInfo // structured signature (optional)
	Doc             string         // documentation comment
	Source          string         // source code of the symbol
}

// FileMetrics contains code metrics
type FileMetrics struct {
	LOC         int // lines of code
	Complexity  int // cyclomatic complexity (estimated)
	ImportCount int
	ExportCount int
	CommentLOC  int
}

// File represents a single source file
type File struct {
	Path    string      // absolute or relative path
	RelPath string      // relative to project root
	Lang    Language    // programming language
	Size    int64       // file size in bytes
	LOC     int         // lines of code
	Imports []Import    // imports in this file
	Exports []Export    // exports from this file
	Metrics FileMetrics // computed metrics
	Content string      // raw content (optional, for analysis)
	Syntax  *SyntaxInfo // AST info (optional)
}

// SyntaxInfo contains parsed syntax information
type SyntaxInfo struct {
	Functions int // number of functions
	Types     int // number of types
	Structs   int // number of structs/interfaces
	Methods   int // number of methods
	Imports   int // number of import statements
}

// Module represents a logical module/package
type Module struct {
	Name       string   // module name
	Path       string   // module path
	Files      []string // files in this module
	Deps       []string // dependencies (other modules)
	DependedBy []string // reverse dependencies
}

// Project represents the whole project
type Project struct {
	Root    string    // project root path
	Name    string    // project name
	Files   []File    // all files
	Modules []Module  // detected modules
	Tree    *TreeNode // file tree structure
	Graph   *Graph    // dependency graph
	Meta    ProjectMeta
}

// ProjectMeta contains project metadata
type ProjectMeta struct {
	TotalLOC     int
	TotalFiles   int
	TotalModules int
	MainLanguage Language
	Languages    map[Language]int // language -> file count
	AnalyzedAt   string
}

// TreeNode represents a node in file tree
type TreeNode struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*TreeNode
	File     *File // non-nil if this is a file node
}

// Graph represents dependency graph
type Graph struct {
	Nodes map[string]*GraphNode // node id -> node
	Edges []*GraphEdge          // edges
}

// GraphNode represents a node in dependency graph
type GraphNode struct {
	ID    string   // unique identifier (file path or module name)
	Label string   // display label
	Type  NodeType // file, module, package
	Data  any      // associated data (File or Module)
}

// NodeType represents graph node type
type NodeType string

const (
	NodeFile    NodeType = "file"
	NodeModule  NodeType = "module"
	NodePackage NodeType = "package"
)

// GraphEdge represents a directed edge in graph
type GraphEdge struct {
	From  string // source node ID
	To    string // target node ID
	Kind  string // import, export, call
	Label string // edge label (optional)
}

// Analysis represents the result of project analysis
type Analysis struct {
	Project     *Project
	Metrics     *AnalysisMetrics
	Warnings    []Warning
	Suggestions []Suggestion
}

// AnalysisMetrics contains aggregated metrics
type AnalysisMetrics struct {
	TotalFiles    int
	TotalLOC      int
	TotalImports  int
	MaxDepth      int      // max dependency depth
	CyclomaticAvg float64  // average complexity
	Hotspots      []string // files with high complexity
}

// Warning represents an analysis warning
type Warning struct {
	File  string
	Line  int
	Msg   string
	Level WarningLevel
}

// WarningLevel represents warning severity
type WarningLevel string

const (
	WarnInfo    WarningLevel = "info"
	WarnWarning WarningLevel = "warning"
	WarnError   WarningLevel = "error"
)

// Suggestion represents a suggestion for improvement
type Suggestion struct {
	File string
	Msg  string
	Rule string
}
