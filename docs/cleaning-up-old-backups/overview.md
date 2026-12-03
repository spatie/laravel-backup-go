---
title: Cleaning up old backups
weight: 1
---

Over time the number of backups and the storage required to store them will grow. At some point you will want to clean up old backups.

```sh
laravel backup:clean
laravel backup:clean --config=database
```

The default strategy will never delete the latest backup regardless of its size or age.

## Determining which backups should be deleted

```go
cfg.Retention = backup.DefaultRetention()
cfg.Retention.AllDays = 7
cfg.Retention.DailyDays = 16
cfg.Retention.WeeklyWeeks = 8
cfg.Retention.MonthlyMonths = 4
cfg.Retention.YearlyYears = 2
maximum := int64(5000 * 1024 * 1024)
cfg.Retention.MaxBytes = &maximum
```

The default strategy keeps all backups for seven days. After that it keeps the newest backup of each day for sixteen more days, each week for eight more weeks, each month for four more months and each year for two more years. These periods are consecutive. Calendar months and years clamp at month end. Weeks use ISO week years.

After applying the age rules, the strategy removes the oldest remaining backups until usage is at or below `MaxBytes`. Set `MaxBytes = nil` for unlimited storage. The newest backup is protected even when it exceeds the limit by itself.

## Creating your own strategy

Set `Config.Strategy` to an implementation of `CleanupStrategy`, or use a function:

```go
cfg.Strategy = backup.CleanupStrategyFunc(func(ctx context.Context, backups []backup.Backup) ([]string, error) {
    if len(backups) < 3 {
        return nil, nil
    }
    return []string{backups[len(backups)-1].Path}, nil
})
```

The collection is sorted newest first. Return the paths to delete. The package rejects paths not in that destination's listing. Custom strategies may deliberately delete the newest archive. The default never does.

`CleanupTries` and `CleanupRetryDelay` configure retries. Use `Config.Clean` to replace the complete cleanup job.

## Get notifications when a cleanup goes wrong

Read the section on [notifications](../sending-notifications/overview).
