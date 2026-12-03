---
title: High level overview
weight: 4
---

## Taking backups

A backup is a .zip file containing all files in the directories you specify and a dump of your database. MySQL, MariaDB, PostgreSQL, SQLite and MongoDB are supported. The .zip file can automatically be copied to any configured Laravel storage disk.

To perform a new backup run `laravel backup:run`. In most cases you'll want to schedule this command.

## Cleaning up old backups

As you create more backups, you'll eventually run out of disk space or have to pay a large storage bill. To prevent this, the package can delete old backups according to a retention strategy. The default strategy never deletes the newest backup.

## Monitoring the health of all backups

A backup is considered unhealthy if the latest backup is too old or if the backups use too much storage. In addition to monitoring the application's own backups, backups of other applications can be monitored as well.
