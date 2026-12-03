---
title: Usage
weight: 3
---

```go
message := backup.From(r).Message
```

In a handler, `r` is `*web.Request`. In a job, listener or command, pass `ctx` instead. The service belongs to that application, so separate test applications do not share configuration.

Customize the service at registration time:

```go
Packages: []laravel.Package{
    backup.New(func(cfg *backup.Config) {
        cfg.Message = "Custom message"
    }),
},
```

For a full service replacement, supply the instance explicitly:

```go
backup.New(func(cfg *backup.Config) {
    cfg.Service = &backup.Service{Message: "Replacement service"}
})
```

The external package tests exercise both overrides through a real host route.

Laravel Go v0.1.0 appends services registered by `Options.Register`, but `ServicesOf` returns the first matching type. Registering a second service of the same type there does not replace the package service. Use the package's explicit configuration instead.
