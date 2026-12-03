---
title: Backing up a non-Laravel application
weight: 2
---

This package is made for Laravel Go applications, but it can back up other applications on the same server too.

Install Laravel Go and this package using the [installation instructions](../installation-and-setup). Set `Config.Files.Include` to the other application's paths. Configure its database connection in Laravel's `config.Config.Database.Connections` and select its name through `Config.Databases`.

When running `laravel backup:run`, the other application will be backed up. The package's file-selection and ZIP types are also exported for use in other tools. Service operations need a Laravel application context for storage, events, configuration and time.
