package vision

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watch starts watching the project and regenerates reports on changes.
func Watch(path string, opts *Options) error {
	return WatchWithOptions(path, opts, DefaultRenderOptions(path))
}

func WatchWithOptions(path string, opts *Options, renderOpts RenderOptions) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("stat path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path must be a directory")
	}

	renderOptions, err := NormalizeRenderOptions(absPath, renderOpts)
	if err != nil {
		return err
	}

	fmt.Println("🔍 Running initial analysis...")
	if err := runGenerateAndDescribe(absPath, opts, renderOptions, true); err != nil {
		return fmt.Errorf("initial generation: %w", err)
	}
	fmt.Println("✅ Initial reports generated")
	fmt.Println()
	fmt.Printf("👀 Watching for changes... output=%s mode=%s (Ctrl+C to stop)\n", renderOptions.OutDir, renderOptions.Mode)
	fmt.Println()

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	defer watcher.Close()

	var debounce *time.Timer

	if err := filepath.Walk(absPath, func(p string, fi os.FileInfo, err error) error {
		if err != nil || !fi.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(absPath, p)
		if shouldSkipDir(rel) || isOutputPath(absPath, renderOptions.OutDir, p) {
			return filepath.SkipDir
		}
		return watcher.Add(p)
	}); err != nil {
		return fmt.Errorf("walk dirs: %w", err)
	}

	done := make(chan error, 1)
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}

				rel, _ := filepath.Rel(absPath, event.Name)
				relSlash := filepath.ToSlash(rel)
				if isOutputPath(absPath, renderOptions.OutDir, event.Name) {
					continue
				}

				if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
					continue
				}

				if debounce != nil {
					debounce.Stop()
				}
				debounce = time.AfterFunc(500*time.Millisecond, func() {
					fmt.Printf("🔄 Change detected: %s\n", relSlash)
					if err := runGenerateAndDescribe(absPath, opts, renderOptions, false); err != nil {
						log.Printf("⚠️ Regeneration error: %v", err)
						return
					}
					fmt.Println("✅ Reports updated")
					fmt.Println("👀 Watching...")
				})

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("Watch error: %v", err)
			}
		}
	}()

	<-done
	return nil
}

func runGenerateAndDescribe(root string, opts *Options, renderOpts RenderOptions, clean bool) error {
	analysisOpts := opts
	if analysisOpts == nil {
		analysisOpts = OptionsExcludingOutput(root, renderOpts.OutDir)
	}
	project, err := Analyze(root, analysisOpts)
	if err != nil {
		return fmt.Errorf("analyze: %w", err)
	}

	if clean {
		if err := GenerateReportsWithOptions(project, root, renderOpts); err != nil {
			return fmt.Errorf("generate reports: %w", err)
		}
		return nil
	}

	if err := UpdateReportsWithOptions(project, root, renderOpts); err != nil {
		return fmt.Errorf("update reports: %w", err)
	}
	return nil
}

func isOutputPath(root string, outDir string, path string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(outDir, absPath)
	if err == nil && (rel == "." || !strings.HasPrefix(rel, "..")) {
		return true
	}
	relRoot, err := filepath.Rel(root, absPath)
	if err != nil {
		return false
	}
	outRel, err := filepath.Rel(root, outDir)
	if err != nil || strings.HasPrefix(outRel, "..") {
		return false
	}
	rootSlash := filepath.ToSlash(relRoot)
	outSlash := filepath.ToSlash(outRel)
	return rootSlash == outSlash || strings.HasPrefix(rootSlash, outSlash+"/")
}

func shouldSkipDir(name string) bool {
	slash := filepath.ToSlash(name)
	skip := []string{
		".git", "node_modules", "vendor", ".venv",
		"__pycache__", ".idea", ".vscode", ".opencode",
		"target", "bin", "dist", "build", "vision",
	}
	for _, item := range skip {
		if slash == item || strings.HasPrefix(slash, item+"/") {
			return true
		}
	}
	if strings.HasPrefix(filepath.Base(slash), ".") && slash != "." {
		return true
	}
	return false
}
