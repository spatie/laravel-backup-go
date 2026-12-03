---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer. After publication:

```sh
go get github.com/spatie/laravel-backup-go@v0.1.0
```

During development, run `go work init . ../laravel-backup-go` from a neighboring application. Do not commit a local `replace` directive.

Requires Laravel Go `go.laravel.com v0.1.0`. Add `backup.New()` to `Packages: []laravel.Package{...}` in `bootstrap/app.go`. Installing the Go module alone does not activate the package.

The package reads `BACKUP_MESSAGE` from the application's environment. Configuration callbacks passed to `New` override environment defaults. Registration uses Laravel's built-in registrar without another package-tools dependency.
