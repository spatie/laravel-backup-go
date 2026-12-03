---
title: Events
weight: 2
---

These events are fired during the backup process. Register listeners with Laravel's `laravel.ListenAtDispatch` when you need to change the current backup before it proceeds.

## BackupWasSuccessful

`backup.BackupWasSuccessful` fires after one destination accepts the archive. Its `DiskName` and `BackupName` fields identify that destination.

## BackupHasFailed

`backup.BackupHasFailed` contains `Err`, `DiskName` and `BackupName`. `Err` supports Go's `errors.Is` and `errors.As`. An empty disk name means the failure was not tied to one destination. With retries, a terminal failure fires after the last attempt. With continue-on-failure, failed destinations also fire individual events.

## BackupManifestWasCreated

`backup.BackupManifestWasCreated` fires before ZIP creation. Its `Manifest` pointer lets a listener add or remove files. Call `Manifest.Add(paths...)` to add files without duplicating existing paths.

## BackupZipWasCreated

`backup.BackupZipWasCreated` fires after the ZIP is closed and before verification and copying. Its `Path` field points to the temporary archive. You can use it for last-minute manipulations.

## DumpingDatabase

`backup.DumpingDatabase` fires before a database is dumped. Its `Database` pointer contains the connection name, filename and dump function. Use `Config.Dump.Configure` to customize the underlying DB Dumper settings.
