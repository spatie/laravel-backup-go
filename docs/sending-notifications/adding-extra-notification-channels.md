---
title: Adding extra notification channels
weight: 2
---

You can add channels or change notification content by setting `Config.Notifications.Deliver`. This callback replaces the built-in notification construction and routing.

```go
cfg.Notifications.Deliver = func(ctx context.Context, notice backup.Notice) error {
    return notification.Send(ctx, AppBackupAlert{Notice: notice}, myNotifiable)
}
```

`AppBackupAlert` is your notification type, implementing `Messages` for your notifiable. Register any custom channels through Laravel's `Options.NotificationChannels`, just as you would for another application notification. This lets you use any provider without naming a Go type after a PHP base class.

The callback runs for backup, cleanup and health events. Inspect `notice.Event` to choose which events to deliver. `--disable-notifications` suppresses this callback as well.
