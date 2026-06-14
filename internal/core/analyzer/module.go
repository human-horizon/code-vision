package analyzer

import (
	"path/filepath"
	"strings"

	"github.com/human-horizon/code-vision/internal/core/model"
)

// ModuleAnalyzer detects project modules
type ModuleAnalyzer struct{}

// NewModuleAnalyzer creates new module analyzer
func NewModuleAnalyzer() *ModuleAnalyzer {
	return &ModuleAnalyzer{}
}

// Name returns analyzer name
func (a *ModuleAnalyzer) Name() string {
	return "module"
}

// Analyze detects modules in project
func (a *ModuleAnalyzer) Analyze(project *model.Project) (*model.Analysis, error) {
	modules := a.detectModules(project)
	a.calculateModuleDeps(project, &modules)
	project.Modules = modules

	return &model.Analysis{
		Project: project,
		Metrics: &model.AnalysisMetrics{},
	}, nil
}

func (a *ModuleAnalyzer) detectModules(project *model.Project) []model.Module {
	moduleFiles := make(map[string][]string)

	for _, file := range project.Files {
		relPath, err := filepath.Rel(project.Root, file.Path)
		if err != nil {
			continue
		}
		dir := filepath.Dir(relPath)
		if dir == "." {
			dir = ""
		}
		modulePath := dir
		if modulePath == "" {
			modulePath = project.Name
		}
		moduleFiles[modulePath] = append(moduleFiles[modulePath], file.Path)
	}

	var modules []model.Module
	for path, files := range moduleFiles {
		name := filepath.Base(path)
		if name == "." || name == "" {
			name = project.Name
		}
		modules = append(modules, model.Module{
			Name:       name,
			Path:       path,
			Files:      files,
			Deps:       []string{},
			DependedBy: []string{},
		})
	}

	return modules
}

func (a *ModuleAnalyzer) calculateModuleDeps(project *model.Project, modules *[]model.Module) {
	moduleMap := make(map[string]*model.Module)
	for i := range *modules {
		moduleMap[(*modules)[i].Path] = &(*modules)[i]
	}

	for _, file := range project.Files {
		fileModule := a.findFileModule(file.Path, project.Root, *modules)
		if fileModule == nil {
			continue
		}
		for _, imp := range file.Imports {
			targetModule := a.findImportModule(imp.From, file.Path, project.Root, *modules)
			if targetModule != nil && targetModule.Path != fileModule.Path {
				if !contains(fileModule.Deps, targetModule.Path) {
					fileModule.Deps = append(fileModule.Deps, targetModule.Path)
				}
				if !contains(targetModule.DependedBy, fileModule.Path) {
					targetModule.DependedBy = append(targetModule.DependedBy, fileModule.Path)
				}
			}
		}
	}
}

func (a *ModuleAnalyzer) findFileModule(filePath, root string, modules []model.Module) *model.Module {
	relPath, err := filepath.Rel(root, filePath)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(relPath)
	if dir == "." {
		dir = ""
	}
	for i := range modules {
		if modules[i].Path == dir {
			return &modules[i]
		}
	}
	return nil
}

func (a *ModuleAnalyzer) findImportModule(importPath, currentFile, root string, modules []model.Module) *model.Module {
	if strings.HasPrefix(importPath, ".") {
		dir := filepath.Dir(currentFile)
		targetPath := filepath.Join(dir, importPath)
		relPath, err := filepath.Rel(root, targetPath)
		if err != nil {
			return nil
		}
		dir = filepath.Dir(relPath)
		if dir == "." {
			dir = ""
		}
		for i := range modules {
			if modules[i].Path == dir {
				return &modules[i]
			}
		}
	}
	return nil
}

func contains(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}
