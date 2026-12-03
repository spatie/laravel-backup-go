---
title: Requirements
weight: 3
---

This backup package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`. CI tests Linux, macOS and Windows. ZIP creation does not require an external executable.

The package needs free disk space where it can create backups. Ensure that you have at least as much free space as the total size of the files you want to back up.

Install `mysqldump` for MySQL, `mariadb-dump` for MariaDB, `pg_dump` for PostgreSQL, `sqlite3` for SQLite or `mongodump` for MongoDB. Configure their paths through `Config.Dump.Configure`. SQLite must be file-backed. An external process cannot read the application's in-memory database.

Database dumps use the released [DB Dumper Go package](https://github.com/spatie/db-dumper-go). Optional dump compression needs `gzip` or `bzip2`, or your custom compressor's executable.

Default ZIP compression supports Store and Deflate. AES-128, AES-192 and AES-256 encryption are supported. Encrypted Deflate uses the encryption library's default compression level. Plain Deflate uses the configured level. PHP's other ZIP compression algorithms are not built in.

AES verification authenticates each compressed entry before reading its contents. Allow enough memory for the largest compressed file when using encryption with `VerifyBackup`. ZIP creation and uploads stream file contents.

Restore backups regularly to test your backup strategy. This package creates backups, it does not restore them.
