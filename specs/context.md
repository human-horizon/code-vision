# Project Context

[2026-05-31] Проблема: `go test` падал из-за vet-предупреждения `fmt.Println arg list ends with redundant newline` в `cmd/code-vision/main.go` → Решение: заменить `fmt.Println` на `fmt.Print` для многострочного usage.

[2026-07-08] Проблема: pnpm 11 не читает поле `pnpm` из package.json → Решение: настройки (onlyBuiltDependencies и др.) писать в `pnpm-workspace.yaml`.

[2026-07-08] Проблема: pnpm 11.9 падает с ERR_PNPM_IGNORED_BUILDS (esbuild) даже при наличии onlyBuiltDependencies → Решение: `strictDepBuilds: false` в pnpm-workspace.yaml (esbuild поставляет бинарник через optionalDependencies, postinstall опционален).

[2026-07-08] Проблема: @solidjs/testing-library в vitest накапливает рендеры между тестами (множественные элементы в DOM) → Решение: явный `afterEach(cleanup)` в каждом тестовом файле.

[2026-07-08] Проблема: tauri.conf.json — frontendDist относителен к `src-tauri/`, а beforeBuildCommand выполняется из `cmd/tauri/` → Решение: пути `../../../web/dist` и `cd ../../web && pnpm build` соответственно.

[2026-07-08] Проблема: старый код использовал `resourceOps.loading/.error` — в Solid это поля самого ресурса (`resource.loading/.error`), а не ResourceActions → Решение: исправлено при переписи SourceViewer.

[2026-07-27] Проблема: при запуске .app через Finder/`open` процесс получает cwd=`/`, sidecar анализировал всю ФС и не успевал поднять API за 15 с — фронтенд показывал "Could not connect to sidecar" → Решение: `initial_work_dir` в main.rs — приоритет: сохранённый last-project (файл в app_config_dir, команда `set_last_project`), затем cwd если не корень, иначе пустой app_config_dir (мгновенный анализ).
