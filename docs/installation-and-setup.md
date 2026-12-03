---
title: Installation and setup
weight: 2
---

You can install the package with Go modules:

```sh
go get github.com/spatie/laravel-backup-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
Packages: []laravel.Package{
    backup.New(func(cfg *backup.Config) {
        cfg.Name = "my-application"
        cfg.Files.Include = []string{"public", "storage/app"}
        cfg.Files.RelativePath = "."
        cfg.Disks = []string{"local", "s3"}
        cfg.VerifyBackup = true
        cfg.Notifications.MailTo = "ops@example.com"
    }),
},
```

Import `backup "github.com/spatie/laravel-backup-go"` and `laravel "go.laravel.com"`. Installing the module alone does not activate it. There is no config publishing command. Typed callbacks are the configuration file.

By default the package includes the application directory, excludes `vendor`, `node_modules` and `storage/framework`, dumps the default database if one is configured, and writes to the `local` disk. Temporary files and local backup destination directories are automatically excluded. A nil source slice inherits these defaults. An empty non-nil slice disables that source.

Settings read from the environment are `BACKUP_NAME`, `BACKUP_TRIES`, `BACKUP_VERIFY`, `BACKUP_CONTINUE_ON_FAILURE`, `BACKUP_ARCHIVE_PASSWORD` and `BACKUP_MAIL_TO`. Callbacks override environment defaults. Application name, base path and database settings are resolved from Laravel's final configuration when the operation runs.

## Scheduling

Add these tasks to your application's schedule:

```go
s.Command("backup:clean").DailyAt("01:00")
s.Command("backup:run").DailyAt("01:30")
s.Command("backup:monitor").DailyAt("03:00")
```

Configure the scheduler and storage disks using [Laravel Go's documentation](https://laravel.com/go/docs/scheduling). Use an external disk as well as local storage. Having a backup is not the same as having a backup strategy!
