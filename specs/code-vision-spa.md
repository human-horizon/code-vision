# Code Vision SPA

## Цель

Превратить code-vision в интерактивную веб-платформу визуализации кода: Go backend + Solid.js frontend.

## Архитектура

### Backend (Go)

HTTP-сервер предоставляет REST API и SSE live-reload.

#### Endpoints

- `GET /api/project` — метаданные проекта (`name`, `root`, `languages`, `metrics`).
- `GET /api/tree` — дерево файлов и папок.
- `GET /api/files?path=...` — список файлов. Без параметра — корень.
- `GET /api/files/{path*}` — детали файла: outline, imports, metrics, source URL.
- `GET /api/source/{path*}` — исходный код файла.
- `GET /api/symbols/{path*}` — символы файла с диапазонами строк.
- `GET /api/symbol/{path*}/{name}` — исходный код конкретного символа.
- `GET /api/graph` — граф зависимостей (nodes + edges).
- `GET /api/metrics` — агрегированные метрики проекта.
- `POST /api/watch` — сменить анализируемую папку (для Tauri).
- `GET /events` — SSE: `connected`, `reload`.
- `GET /` — статический SPA (`dist/index.html`) или встроенные HTML-отчёты.
- `GET /*` — статические ассеты SPA.

#### CLI

```bash
code-vision watch [path] --port 8080 --open --static-dir <dir> --api-only
```

- `--api-only` — только API, без раздачи frontend (для Tauri sidecar).
- `--static-dir` — раздавать готовый SPA из указанной папки.
- Автоопределение `dist` рядом с бинарником.

### Frontend (Solid.js + Tailwind + Tailwind Variants)

SPA с экранами:

- **Dashboard** — ключевые метрики проекта, топ файлов по сложности, языки.
- **Explorer** — tree view файлов, outline выбранного файла, source viewer.
- **Graph** — интерактивный граф зависимостей.
- **Symbols** — поиск по всем символам проекта.

### Tauri Desktop

`cmd/tauri` — Tauri 2 desktop обёртка поверх SPA.

- Rust backend запускает Go sidecar (`code-vision-sidecar`) в режиме `--api-only`.
- Frontend (Tauri webview) общается с Go по HTTP через `http://localhost:18765`.
- Нативный диалог выбора папки (`select_folder`) + `POST /api/watch` для смены проекта.
- Sidecar бинарник: `cmd/tauri/src-tauri/binaries/code-vision-sidecar-<target>`.

### Режимы

- `code-vision watch [path] --port 8080 --open` — запускает backend + SPA, live reload.
- `code-vision watch [path] --api-only --port 18765` — API-only режим для Tauri sidecar.
- `code-vision generate [path] --out ./code-vision` — генерирует статический SPA с предзагруженными JSON-данными.

## Модель данных API

### Project

```json
{
  "name": "code-vision",
  "root": "/Users/a/Space/Projects/HumanHorizon/code-vision",
  "languages": { "go": 42, "typescript": 5 },
  "metrics": {
    "totalFiles": 50,
    "totalLOC": 5000,
    "avgComplexity": 3.5,
    "maxComplexity": 25
  }
}
```

### File

```json
{
  "path": "pkg/vision/generator.go",
  "name": "generator.go",
  "lang": "go",
  "size": 27648,
  "loc": 733,
  "complexity": 129,
  "exports": [...],
  "imports": [...]
}
```

### Export (Symbol)

```json
{
  "name": "DefaultRenderOptions",
  "kind": "function",
  "line": 25,
  "startLine": 25,
  "endLine": 27,
  "signature": "func DefaultRenderOptions(projectRoot string) RenderOptions",
  "parsedSignature": {
    "name": "DefaultRenderOptions",
    "params": [{"name": "projectRoot", "type": "string"}],
    "returns": ["RenderOptions"]
  },
  "doc": "..."
}
```

## Фазы реализации

1. ✅ **Backend API** — endpoints `/api/project`, `/api/tree`, `/api/files`, `/api/source`, `/api/symbol`, `/api/graph`, `/api/metrics`, `/api/watch`.
2. ✅ **Source-on-click** — endpoint `/api/symbol/{path}/{name}` возвращает исходный код символа.
3. ✅ **Frontend foundation** — Solid.js app, tabs, API client, Gruvbox тема.
4. ✅ **Explorer screen** — tree view + outline + source viewer.
5. ✅ **Dashboard screen** — метрики и диаграммы (Chart.js).
6. ✅ **Graph screen** — визуализация зависимостей (D3).
7. ✅ **Tauri desktop** — Go sidecar, folder dialog, API-only режим.
8. ⏳ **Generate static SPA** — билд frontend + JSON data.

## Текущий фокус

Tauri desktop завершён; остался static generate mode.
