---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `staticcheck ./...` for additional Go diagnostics. Install it with `go install honnef.co/go/tools/cmd/staticcheck@latest`.

Install `sqlite3` and `7z` to run the database and encrypted-archive integration tests. The suite uses isolated Laravel applications, native lifecycle events, storage and notification fakes, custom replacement implementations and Laravel's clock. It also checks file selection with broken links and symlink cycles.

Run `go run ./scripts/check-module-zip.go` before releasing. It checks every file, including documentation and fixtures, against Go's module archive filename and size rules. CI and the Release workflow run this check too. Passing tests alone do not prove that a module can be downloaded from the public proxy.
