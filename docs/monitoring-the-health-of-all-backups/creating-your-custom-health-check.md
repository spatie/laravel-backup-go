---
title: Creating your custom health check
weight: 2
---

Create a custom health check by implementing `backup.HealthCheck`. Return an error if the backup is unhealthy.

```go
cfg.Monitors = []backup.Monitor{{
    Name: "my-application",
    Disks: []string{"local"},
    Checks: []backup.HealthCheck{
        backup.HealthCheckFunc(func(ctx context.Context, destination backup.Destination, backups []backup.Backup) error {
            if len(backups) < 2 {
                return errors.New("at least two backups are required")
            }
            return nil
        }),
    },
}}
```

The destination contains its name, disk name and storage implementation. Backups are sorted newest first. The monitor collects all check failures for reachable destinations. A custom check is used by both `backup:list` and `backup:monitor`.
