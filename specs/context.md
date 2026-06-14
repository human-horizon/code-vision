# Project Context

[2026-05-31] Проблема: `go test` падал из-за vet-предупреждения `fmt.Println arg list ends with redundant newline` в `cmd/code-vision/main.go` → Решение: заменить `fmt.Println` на `fmt.Print` для многострочного usage.
