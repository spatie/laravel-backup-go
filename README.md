# Back up application files and databases, clean old backups and monitor their health

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-backup-go?style=flat-square)](https://github.com/spatie/laravel-backup-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-backup-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-backup-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-backup-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-backup-go)

Back up application files and databases, clean old backups and monitor their health

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-backup-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-backup-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-backup-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    backup "github.com/spatie/laravel-backup-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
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
    }
}
```

Database backups use [DB Dumper Go](https://github.com/spatie/db-dumper-go) and the database's dump executable. ZIP archives support Store, Deflate and AES password encryption.

Symlinks, including broken links, are skipped unless `Files.FollowLinks` is enabled. Following a broken link returns an error.

## Usage

```sh
laravel backup:run
laravel backup:clean
laravel backup:monitor
laravel backup:list
```

Use `--only-db`, `--only-files`, `--only-to-disk=s3`, repeated `--exclude=path`, `--filename=backup.zip`, `--config=profile`, `--tries=3` or `--isolated` to customize a run. You can also call `backup.From(ctx).Run(ctx, backup.RunOptions{})`.

Cleanup strategies, health checks, database dumpers, storage disks, notification recipients and complete backup or cleanup jobs are replaceable through configuration. Lifecycle events let you add files or modify an archive before upload. The default retention strategy never deletes the newest backup.

This is a port of [spatie/laravel-backup](https://github.com/spatie/laravel-backup). The docs keep the PHP package's page structure and describe Go-specific differences, including typed profiles, context cancellation and JSON command output. No automatic restore command is included.

See the [documentation](https://spatie.be/docs/laravel-backup-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-backup-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
