package analyzer

import (
	"fmt"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// MetricsAnalyzer computes project metrics
type MetricsAnalyzer struct{}

// NewMetricsAnalyzer creates new metrics analyzer
func NewMetricsAnalyzer() *MetricsAnalyzer {
	return &MetricsAnalyzer{}
}

// Name returns analyzer name
func (a *MetricsAnalyzer) Name() string {
	return "metrics"
}

// Analyze computes metrics for project
func (a *MetricsAnalyzer) Analyze(project *model.Project) (*model.Analysis, error) {
	metrics := &model.AnalysisMetrics{
		Hotspots: []string{},
	}

	totalLOC := 0
	totalImports := 0
	complexitySum := 0

	languages := make(map[model.Language]int)

	for _, file := range project.Files {
		totalLOC += file.LOC
		totalImports += len(file.Imports)
		metrics.TotalFiles++

		complexitySum += file.Metrics.Complexity

		languages[file.Lang]++

		if file.Metrics.Complexity > 10 {
			metrics.Hotspots = append(metrics.Hotspots, file.Path)
		}
	}

	metrics.TotalLOC = totalLOC
	metrics.TotalImports = totalImports

	if metrics.TotalFiles > 0 {
		metrics.CyclomaticAvg = float64(complexitySum) / float64(metrics.TotalFiles)
	}

	var maxCount int
	for lang, count := range languages {
		if count > maxCount {
			project.Meta.MainLanguage = lang
			maxCount = count
		}
	}
	project.Meta.Languages = languages
	project.Meta.TotalLOC = totalLOC
	project.Meta.TotalFiles = metrics.TotalFiles

	return &model.Analysis{
		Project:     project,
		Metrics:     metrics,
		Warnings:    a.findWarnings(project, metrics),
		Suggestions: a.findSuggestions(project, metrics),
	}, nil
}

func (a *MetricsAnalyzer) findWarnings(p *model.Project, m *model.AnalysisMetrics) []model.Warning {
	var warnings []model.Warning
	for _, file := range p.Files {
		if file.LOC > 500 {
			warnings = append(warnings, model.Warning{
				File:  file.Path,
				Level: model.WarnWarning,
				Msg:   fmt.Sprintf("Large file: %d LOC", file.LOC),
			})
		}
	}
	return warnings
}

func (a *MetricsAnalyzer) findSuggestions(p *model.Project, m *model.AnalysisMetrics) []model.Suggestion {
	var suggestions []model.Suggestion
	for _, file := range p.Files {
		if file.LOC > 300 {
			suggestions = append(suggestions, model.Suggestion{
				File: file.Path,
				Msg:  "Consider splitting into smaller modules",
				Rule: "max-file-size",
			})
		}
	}
	return suggestions
}

// GetMetricsSummary returns human-readable summary
func GetMetricsSummary(m *model.AnalysisMetrics) string {
	return fmt.Sprintf(
		"Files: %d | LOC: %d | Imports: %d | Avg Complexity: %.1f",
		m.TotalFiles, m.TotalLOC, m.TotalImports, m.CyclomaticAvg,
	)
}
