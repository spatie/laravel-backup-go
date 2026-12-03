---
title: Customizing the notifiable
weight: 3
---

Laravel's notifications are sent to a notifiable. A notifiable supplies the addresses and routes for its channels.

By default the package uses `notification.Routes` from the configured mail, Slack, Discord and webhook destinations. To use your own notifiable type, set `Config.Notifications.Deliver` and call `notification.Send` or `notification.Queue` with your notification and recipient.

```go
cfg.Notifications.Deliver = func(ctx context.Context, notice backup.Notice) error {
    return notification.Queue(ctx, OpsBackupAlert{Notice: notice}, opsTeam)
}
```

Your notification's `Messages` method takes the type of `opsTeam`. Its methods such as `MailAddress` or `SlackRoute` choose the routes. Laravel registers and serializes queued channel delivery jobs, so do not put live connections or callbacks in job payloads.

Use this callback rather than registering a second `*backup.Service`. Laravel Go v0.1.0 service lookup does not use later registrations as overrides.
