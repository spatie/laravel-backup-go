---
title: Events
weight: 3
---

## HealthyBackupWasFound

`backup.HealthyBackupWasFound` fires when all checks pass for a destination. It contains `DiskName` and `BackupName`.

## UnhealthyBackupWasFound

`backup.UnhealthyBackupWasFound` fires when a destination is unhealthy or unreachable. It contains `DiskName`, `BackupName` and `Failures`. Each failure has a `Check` name and a `Message` explaining what went wrong.
