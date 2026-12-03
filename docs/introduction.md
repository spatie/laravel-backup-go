---
title: Introduction
weight: 1
---

This Laravel Go package creates a backup of your application. The backup is a zipfile that contains all files in the directories you specify along with a dump of your database. The backup can be stored on any of the filesystems you have configured. The package can also notify you via mail, Slack, Discord or a webhook when something goes wrong with your backups.

Feeling paranoid about backups? Don't be! You can back up your application to multiple filesystems at once.

Once installed, making a backup of your files and databases is very easy. Just run:

```sh
laravel backup:run
```

In addition to making the backup, the package can also clean up old backups, monitor the health of the backups, and show an overview of all backups.

Start with [installation and setup](installation-and-setup).
