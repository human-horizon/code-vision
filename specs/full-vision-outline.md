# Полноценный outline и описания файлов Vision

## Контекст
Vision уже генерирует `vision/README.md` и `vision/files/**.md`, но outline для Go/JS/TS слабый, конфигурационные файлы описываются как обычные файлы, а служебная папка `vision/` может попадать в анализ.

## Цель
Сделать генерацию описаний файлов достаточно полезной для навигации по проекту: кодовые файлы получают подробный outline с сигнатурами и документацией, а конфигурационные файлы получают объяснение назначения и ключевых настроек.

## Что изменится
1. `internal/core/model/types.go` — расширение `Export` полями `Signature` и `Doc`.
2. `internal/core/parser/go_parser.go` — полноценный Go outline через AST.
3. `internal/core/parser/js_parser.go` — более сильный JS/TS outline через устойчивые регулярные шаблоны и контекст строк.
4. `internal/core/parser/tree.go` — исключение `vision/` из обхода.
5. `pkg/vision/generator.go` — описания конфигов, улучшенный outline, ссылки на оригиналы, без таблиц.
6. `pkg/vision/watcher.go` — инкрементальная генерация без полной очистки.

## Детали реализации
1. Go parser извлекает функции, методы, структуры, интерфейсы, const, var с line, signature, doc.
2. JS/TS parser извлекает import/export, functions, classes, interfaces, types, const/let/var с signature/doc/line.
3. Generator определяет конфиги по имени файла: `package.json`, `go.mod`, `tsconfig.json`, `vite.config.*`, `tailwind.config.*`, `Cargo.toml`, `Dockerfile`, `.gitignore`, `Taskfile.yaml`.
4. Для конфигов generator пишет назначение файла и ключевые настройки списками, без markdown-таблиц.
5. Для медиа/бинарных файлов generator пишет только метаданные.

## Критерии приёмки
- [ ] `go build ./cmd/code-vision` проходит.
- [ ] `code-vision generate .` не включает `vision/` в анализ.
- [ ] В `vision/files/**/*.md` нет markdown-таблиц.
- [ ] Go файлы показывают сигнатуры и документацию.
- [ ] TS/JS файлы показывают классы/функции/типы/константы.
- [ ] Конфиги получают человекочитаемое описание назначения и настроек.
