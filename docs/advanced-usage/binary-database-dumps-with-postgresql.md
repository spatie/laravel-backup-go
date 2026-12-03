---
title: Binary database dumps with PostgreSQL
weight: 3
---

PostgreSQL can produce binary database dumps through `pg_dump`. These may be smaller than SQL dumps and faster to restore. See the [pg_dump flags](https://www.postgresql.org/docs/current/app-pgdump.html).

```go
cfg.Dump.Configure = func(name string, dumper *dbdumper.Dumper) error {
    dumper.ExtraOptions = append(dumper.ExtraOptions, "--format=c")
    return nil
}
cfg.Dump.Extension = "backup"
```

Import `dbdumper "github.com/spatie/db-dumper-go"`. Options are literal arguments, not shell fragments. Do not add shell quoting or pipes. Restore a custom-format dump with `pg_restore`, not `psql`.
