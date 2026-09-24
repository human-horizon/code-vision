# Пересборка фронтенда Code Vision: Tauri 2 + SolidJS + Tailwind 4 + tailwind-variants

## Контекст

Фронтенд (~1000 строк) живёт в `cmd/webview/frontend`: Solid 1.8, Tailwind **3.4** через PostCSS, **npm** (есть `package-lock.json`), tailwind-variants используется точечно. Дополнительно существует мёртвый статический прототип `cmd/tauri/frontend/index.html`.

Проблемы:
1. Два фронтенда, один — мусор.
2. Tailwind 3 вместо 4; npm вместо pnpm (нарушение конвенции).
3. Пути к фронтенду захардкожены: `resolveStaticDir` в `cmd/code-vision/main.go` (включая хардкод `../Projects/HumanHorizon/...`), `tauri.conf.json`, `Taskfile.yml`.
4. Дизайна как системы нет: gruvbox-палитра + разрозненные utility-классы.

## Цель

Чистый ребилд UI на **Tailwind CSS 4 + tailwind-variants** с системным дизайн-слоем и модернизация инфраструктуры (**pnpm**, Tailwind 4, единая локация `web/`). Функционал приложения сохраняется полностью.

## Что НЕ меняется

- Go: парсеры, анализаторы, сервер, CLI, TUI.
- Rust: логика `main.rs` (sidecar, команды, события).
- API-контракты между фронтендом и бэкендом.

## Принятые решения

1. **Локация фронтенда:** `web/` в корне репозитория (как в `SPEC.md`).
2. **Стек:** Vite + vite-plugin-solid, SolidJS 1.9.x, TypeScript strict, Tailwind CSS 4 (`@tailwindcss/vite`, CSS-first конфигурация через `@theme`), tailwind-variants, d3 (граф), chart.js (дашборд).
3. **Пакетный менеджер:** pnpm.
4. **Тесты:** Vitest + `@solidjs/testing-library`; моки `@tauri-apps/api` и сети. E2E — Playwright с route-моками API.
5. **Линтер:** ESLint flat config + typescript-eslint + eslint-plugin-solid.
6. **Правки бэкенда — минимальные, только пути:**
   - `cmd/code-vision/main.go` → `resolveStaticDir`: кандидаты `web/dist` вместо `cmd/webview/frontend/dist` (убрать хардкод абсолютного пути).
   - `cmd/tauri/src-tauri/tauri.conf.json` → `frontendDist: "../../../web/dist"` (относительно `src-tauri`), `beforeBuildCommand: "cd ../../web && pnpm build"` (выполняется из `cmd/tauri`).

## Что изменится

**Создать:**
```
web/
├── package.json          # pnpm, скрипты dev/build/test/lint
├── pnpm-lock.yaml
├── vite.config.ts        # solid + tailwindcss плагины, alias ~/
├── tsconfig.json         # strict
├── eslint.config.js      # flat config
├── index.html
├── src/
│   ├── index.tsx
│   ├── index.css         # @import "tailwindcss" + @theme (gruvbox токены)
│   ├── App.tsx           # header + 4 вкладки + sidecar-handshake
│   ├── types.ts          # перенос API-типов без изменений
│   ├── lib/
│   │   ├── api.ts        # тот же контракт: project/tree/file/source/symbol/graph/metrics/watch/generate
│   │   ├── tauri.ts      # isTauri, selectFolder, getSidecarURL, openFolder
│   │   └── utils.ts
│   ├── ui/               # дизайн-система на tailwind-variants
│   │   ├── button.tsx
│   │   ├── card.tsx
│   │   ├── tabs.tsx
│   │   ├── badge.tsx
│   │   ├── spinner.tsx
│   │   └── panel.tsx
│   └── components/
│       ├── Explorer.tsx      # 3-pane: FileTree | SourceViewer | Outline
│       ├── FileTree.tsx
│       ├── SourceViewer.tsx
│       ├── Outline.tsx
│       ├── Dashboard.tsx     # метрики + chart.js
│       ├── Graph.tsx         # d3 force-граф
│       └── ProjectDashboard.tsx
└── tests/
    ├── unit/             # vitest: lib + ui-примитивы
    └── e2e/              # playwright: 4 вкладки с моками API
```

**Удалить:**
- `cmd/webview/frontend/` (целиком, включая `package-lock.json`, `postcss.config.js`, `tailwind.config.js`)
- `cmd/tauri/frontend/` (мёртвый прототип)

**Изменить:**
- `cmd/code-vision/main.go` — `resolveStaticDir`: кандидаты `web/dist`
- `cmd/tauri/src-tauri/tauri.conf.json` — пути фронтенда
- `Taskfile.yml` — npm → pnpm, `cmd/webview/frontend` → `web`
- `.gitignore` — добавить `web/dist`, `web/node_modules` (частично покрыто глобальными паттернами — проверить)

## Детали реализации

### 1. Дизайн-система

- Палитра **gruvbox dark** переносится в `@theme` как семантические токены: `--color-bg`, `--color-bg-soft`, `--color-bg-muted`, `--color-fg`, `--color-fg-muted`, акценты `--color-accent-*` (yellow/blue/red/green/aqua/purple/orange).
- Все повторяющиеся паттерны (вкладки, кнопки, карточки, бейджи языков, панели) — только через `tv()` в `web/src/ui/`. Прямые utility-классы в компонентах — для раскладки, не для вариантов.
- Иконки файлов — существующий emoji-набор из `SPEC.md`.

### 2. Сохраняемое поведение

- `App`: вкладки Explorer/Dashboard/Graph/Projects, синхронизация вкладки с `?tab=` в URL; sidecar-handshake через событие `sidecar-ready` + fallback-поллинг `get_sidecar_url` (15 с); экран «Connecting to sidecar…» и ошибка подключения; кнопка **Open Folder** только в Tauri → `api.watchFolder` + reload.
- `Explorer`: дерево файлов с иконками и раскрытием; выбор файла → `SourceViewer` (подсветка с бэкенда) + `Outline` (экспорты с сигнатурами).
- `Dashboard`: карточки метрик + графики chart.js (языки, LOC).
- `Graph`: d3 force-layout по `/api/graph`.
- `ProjectDashboard`: список/метрики проекта, действие `generate`.
- API-клиент: тот же набор эндпоинтов и типов (`types.ts` переносится 1:1).

### 3. Тесты

- **Unit (Vitest):** `api.ts` (мок `fetch`), `tauri.ts` (мок `@tauri-apps/api`), ui-примитивы (варианты `tv()`), FileTree (раскрытие/выбор с моком api).
- **E2E (Playwright):** dev-сервер + `page.route` моки `/api/*`; сценарии: переключение вкладок, открытие файла в Explorer, ошибка sidecar.

## Критерии приёмки

- [x] `cmd/webview/frontend` и `cmd/tauri/frontend` удалены
- [x] Фронтенд собирается из `web/`: `pnpm build` без ошибок
- [x] `pnpm test` (unit) — зелёный (16/16)
- [x] `pnpm exec playwright test` (e2e с моками) — зелёный (3/3)
- [x] `pnpm lint` — без ошибок (0 errors, 11 warnings)
- [x] Все 4 вкладки работают, поведение 1:1 со старой версией (проверено E2E: вкладки, URL-синхронизация, выбор файла)
- [x] Tailwind 4, ни одного файла конфигурации Tailwind 3 (`tailwind.config.js`, `postcss.config.js`) не осталось
- [x] Ни одного npm-артефакта (`package-lock.json`) в репозитории
- [x] `go test ./...` — зелёный (бэкенд не сломан)
- [x] `cargo check` в `cmd/tauri/src-tauri` — зелёный
- [x] `cargo tauri build` на macOS — приложение собирается (Vision.app + DMG) и запускается с sidecar (`Serving at http://localhost:18765`)
- [x] Нет платформозависимых путей (кроссплатформенность macOS/Windows/Linux обеспечена кодом; полная сборка проверена на macOS)

## Верификация

| Проверка | Команда |
|---|---|
| Unit-тесты | `cd web && pnpm test` |
| E2E | `cd web && pnpm exec playwright test` |
| Линтер + типы | `cd web && pnpm lint && pnpm exec tsc --noEmit` |
| Go | `go test ./... && go vet ./...` |
| Rust | `cd cmd/tauri/src-tauri && cargo check` |
| Сборка приложения | `task build:tauri` (macOS) |
| Ручной прогон | `task run:tauri` → 4 вкладки, Open Folder, sidecar |
