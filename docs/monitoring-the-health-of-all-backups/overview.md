---
title: Monitoring the health of all backups
weight: 1
---

The package can check the health of backups for every application where it is installed. A backup is unhealthy if the latest backup is too old or the backups require too much storage.

## Installation

We recommend setting up a separate Laravel Go application for monitoring, preferably on a separate server. This ensures you can be notified even if an application you are monitoring is broken.

Use a central storage disk, like S3, for your backups. Local disks work too, but the monitor must be able to read them.

Follow the regular [installation instructions](../installation-and-setup), then schedule:

```go
s.Command("backup:monitor").DailyAt("03:00")
```

## Specifying which backups should be monitored

```go
cfg.Monitors = []backup.Monitor{
    {
        Name: "my-application",
        Disks: []string{"s3"},
        Checks: []backup.HealthCheck{
            backup.MaximumAge(24 * time.Hour),
            backup.MaximumStorage(5000 * 1024 * 1024),
        },
    },
}
```

`MaximumAge` fails when there are no backups or the newest backup is at least the configured age. `MaximumStorage` fails when total bytes exceed its limit. Remove a check if you don't need it. The monitor name must match the backup name of the application being backed up.

Reachability is checked first by listing the destination. Unreachable destinations skip other checks. Each operation takes a fresh listing. Default timestamp filenames supply the backup date. Custom filenames use storage modification times.

## Get notifications of healthy or unhealthy backups

Read the section on [notifications](../sending-notifications/overview). `backup:monitor` returns a nonzero exit status if any destination is unhealthy.

## Checking all backups

```sh
laravel backup:list
```

This command prints JSON with names, disks, reachability, backup dates, sizes and failed checks. It does not send notifications and exits successfully even when a destination is unhealthy. Applications can call `backup.From(ctx).Statuses(ctx, "")` for the same data.
