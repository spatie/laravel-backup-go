---
title: Events
weight: 2
---

## CleanupWasSuccessful

`backup.CleanupWasSuccessful` fires when old backups have been removed from a destination. It contains `DiskName` and `BackupName`.

## CleanupHasFailed

`backup.CleanupHasFailed` fires when something goes wrong during cleanup. It contains `Err`, `DiskName` and `BackupName`. The error wraps the underlying storage or strategy error. Delete failures are returned, not logged as successful cleanup.
