# Vision System

## Контекст

Модульная система визуализации контекста файлов проекта в виде инфографики. Бэкенд на Go, рендеринг в TUI (Bubble Tea) или GUI (WebView).

## Цель

Создать Go-библиотеку/CLI для анализа кода с рендерерами:
- **TUI** — терминальный интерфейс (Bubble Tea)
- **GUI** — графический интерфейс (WebView)

## Стек

- **Go** — ядро, парсеры, анализаторы
- **Bubble Tea** (TUI framework) — терминальный интерфейс
- **Tauri** — графический desktop (Rust + WebView)
- **Solid.js + Tailwind** — фронтенд

## Архитектура

```
vision/
├── cmd/
│   ├── vision/          # CLI (Go)
│   │   └── main.go
│   ├── webui/          # WebUI сервер
│   │   └── main.go
│   └── tui/            # TUI приложение
│       └── main.go
├── internal/
│   ├── core/           # Ядро
│   │   ├── model/      # Модели данных
│   │   ├── parser/     # Парсеры файлов
│   │   └── analyzer/   # Анализаторы
│   └── ui/             # UI компоненты
│       ├── tree/
│       ├── graph/
│       └── metrics/
├── web/                # WebView frontend
│   ├── src/            # Solid.js
│   ├── package.json
│   └── vite.config.ts
└── go.mod
```

## Модель данных (core/model)

```go
type Project struct {
    Root    string
    Name    string
    Files   []File
    Modules []Module
    Tree    *TreeNode
    Graph   *Graph
    Meta    ProjectMeta
}

type File struct {
    Path     string
    Lang     Language
    Size     int64
    LOC      int
    Imports  []Import
    Exports  []Export
    Metrics  FileMetrics
}

type TreeNode struct {
    Name     string
    Path     string
    IsDir    bool
    Children []*TreeNode
    File     *File
}

type Graph struct {
    Nodes []*GraphNode
    Edges []*GraphEdge
}

type Language string

const (
    LangGo       Language = "go"
    LangJS       Language = "javascript"
    LangTS       Language = "typescript"
    LangPython   Language = "python"
    LangRust     Language = "rust"
    LangImage    Language = "image"
    LangAudio    Language = "audio"
    LangVideo    Language = "video"
    LangPDF      Language = "pdf"
    LangEPUB     Language = "epub"
)
```

## Парсеры (core/parser)

- **GoParser** — Go файлы (AST)
- **JSParser** — JS/TS/JSX/TSX
- **JSONParser** — JSON

## Анализаторы (core/analyzer)

- **MetricsAnalyzer** — LOC, complexity, hotspots
- **DependencyAnalyzer** — граф зависимостей
- **ModuleAnalyzer** — выделение модулей

## CLI

```bash
vision [command] [flags]

Commands:
  vision analyze <path>     # Анализ проекта (JSON)
  vision tree <path>        # Дерево файлов
  vision graph <path>       # Граф зависимостей
  vision tui [path]         # Запуск TUI
  vision webui [path]       # Запуск WebUI
```

## Файловые иконки

```go
🐹 Go    📜 JS    📘 TS    ⚛️ JSX/TSX
🐍 Python  🦀 Rust  📋 JSON  📝 Markdown
📁 Folder  📕 PDF  📖 EPUB  🖼️ Images
🎵 Audio  🎬 Video
```

## Критерии приёмки

- [ ] Go модуль с корректным go.mod
- [ ] Go parser (AST, imports, exports, complexity)
- [ ] JS/TS parser (regex-based)
- [ ] File tree builder с иконками
- [ ] Dependency graph builder
- [ ] Metrics analyzer (LOC, hotspots)
- [ ] TUI: Bubble Tea с Tree/Graph/Table views
- [ ] WebUI: Go server + Solid.js frontend
- [ ] Desktop: WebView с embedded browser
