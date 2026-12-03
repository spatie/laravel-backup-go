---
title: Isolated mode
weight: 5
---

If your scheduler runs on multiple servers, you may limit backup commands to one server:

```sh
laravel backup:run --isolated
laravel backup:clean --isolated
```

The first process obtains a Laravel cache lock. Other backup commands using `--isolated` skip their work while it is held. The lock is shared across the package's commands and profiles, and expires after 24 hours. An operation must finish within that lease.

Use a shared cache store such as Redis or a database. An in-memory cache only coordinates calls inside one process, not different servers. The lock is released after success or failure. Interruptions cancel the operation through its context.
