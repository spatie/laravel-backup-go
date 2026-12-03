---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `go run ./scripts/check-module-zip.go` before releasing. It checks every file, including documentation and fixtures, against Go's module archive filename and size rules. CI and the Release workflow run this check too. Passing tests alone do not prove that a module can be downloaded from the public proxy.
