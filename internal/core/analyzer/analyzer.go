package analyzer

import (
	"fmt"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// Analyzer is interface for project analysis
type Analyzer interface {
	Analyze(project *model.Project) (*model.Analysis, error)
	Name() string
}

// AnalyzerRegistry manages analyzers
type AnalyzerRegistry struct {
	analyzers map[string]Analyzer
}

// NewRegistry creates analyzer registry
func NewRegistry() *AnalyzerRegistry {
	return &AnalyzerRegistry{
		analyzers: make(map[string]Analyzer),
	}
}

// Register adds analyzer to registry
func (r *AnalyzerRegistry) Register(a Analyzer) {
	r.analyzers[a.Name()] = a
}

// Get returns analyzer by name
func (r *AnalyzerRegistry) Get(name string) (Analyzer, bool) {
	a, ok := r.analyzers[name]
	return a, ok
}

// RunAll runs all registered analyzers
func (r *AnalyzerRegistry) RunAll(project *model.Project) (*model.Analysis, error) {
	analysis := &model.Analysis{
		Project:     project,
		Metrics:     &model.AnalysisMetrics{},
		Warnings:    []model.Warning{},
		Suggestions: []model.Suggestion{},
	}

	for _, a := range r.analyzers {
		result, err := a.Analyze(project)
		if err != nil {
			return nil, fmt.Errorf("analyzer %s: %w", a.Name(), err)
		}
		if result.Metrics != nil {
			if analysis.Metrics == nil {
				analysis.Metrics = result.Metrics
			}
		}
		analysis.Warnings = append(analysis.Warnings, result.Warnings...)
		analysis.Suggestions = append(analysis.Suggestions, result.Suggestions...)
	}

	return analysis, nil
}

// DefaultRegistry returns registry with default analyzers
func DefaultRegistry() *AnalyzerRegistry {
	r := NewRegistry()
	r.Register(NewMetricsAnalyzer())
	r.Register(NewDependencyAnalyzer())
	r.Register(NewModuleAnalyzer())
	return r
}
