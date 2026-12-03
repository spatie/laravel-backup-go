---
title: Isolated mode
weight: 5
---

If your application's scheduler is running on multiple servers, you may limit the backup job to only execute on a single server.

To indicate that the task should run on only one server, use the `--isolated` option when running the task:

```sh
laravel backup:run --isolated
```

The first server to obtain the task secures an atomic lock to prevent other servers from running backup commands at the same time. In the Go package this lock is shared across commands and configuration profiles, and expires after 24 hours.

Your application must use a shared cache store such as Redis or a database. All servers must communicate with the same central cache server. The in-memory store cannot coordinate different servers.

The following commands support the `--isolated` option:

- `backup:run`
- `backup:clean`
- `backup:monitor`
- `backup:list`
