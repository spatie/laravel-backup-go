---
title: Adding extra files to a backup
weight: 1
---

The package ships with a `BackupManifestWasCreated` event that enables you to add files to the backup ZIP.

When the backup starts, the package creates a manifest of all selected files and database dumps. Before it creates the ZIP it fires this event. Register a dispatch-time listener so it runs before archive creation, even inside a transaction:

```go
Listeners: []laravel.Listener{
    laravel.ListenAtDispatch(func(ctx context.Context, e backup.BackupManifestWasCreated) error {
        e.Manifest.Add("/path/to/generated-report.csv")
        return nil
    }),
},
```

The manifest's `Files` slice is also exported if you need to remove or reorder entries. `Add` ignores empty paths and duplicates. The archive rejects duplicate ZIP entry names. Added files must remain readable until ZIP creation finishes.
