---
title: Sending notifications
weight: 1
---

The package uses Laravel's native notifications to let you know that your backups are OK, or not. Out of the box it sends notifications via mail, Slack, Discord and a generic JSON webhook.

## Configuration

```go
cfg.Notifications.MailTo = "ops@example.com"
cfg.Notifications.MailFrom = mail.Addr("backups@example.com", "Backups")
cfg.Notifications.Slack = slack.Route{Webhook: "https://hooks.slack.com/services/..."}
cfg.Notifications.DiscordURL = "https://discord.com/api/webhooks/..."
cfg.Notifications.WebhookURL = "https://example.com/backup-events"
cfg.Notifications.Channels = map[string][]string{
    "BackupHasFailed": {"mail", "slack", "discord", "webhook"},
    "UnhealthyBackupWasFound": {"mail"},
    "CleanupHasFailed": {"mail"},
    "BackupWasSuccessful": {"mail"},
    "HealthyBackupWasFound": {"mail"},
    "CleanupWasSuccessful": {"mail"},
}
```

Import `go.laravel.com/mail` and `go.laravel.com/slack`. Leave `Channels` nil to use mail for all six events. An empty map disables built-in notifications. Unconfigured routes are skipped. Mail uses Laravel's configured sender unless `MailFrom` overrides it. Set `DiscordUsername` and `DiscordAvatarURL` to override the webhook identity.

The generic webhook receives JSON containing `event`, `backup_name`, `disk_name`, `message` and optional `failures`. Failed HTTP status codes return an error. Discord messages are limited to 2,000 characters.

`--disable-notifications` is scoped to one operation. Events and logging still work. Notification delivery errors are returned, not silently swallowed.
