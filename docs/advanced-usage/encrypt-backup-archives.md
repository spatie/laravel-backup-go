---
title: Encrypt backup archives
weight: 4
---

It's common to encrypt backups before storing them somewhere to prevent unauthorized access. Set `BACKUP_ARCHIVE_PASSWORD` to enable client-side ZIP password encryption.

```go
cfg.Archive.Password = archivePassword
cfg.Archive.Encryption = backup.AES256
```

Supported values are `NoEncryption`, `AES128`, `AES192` and `AES256`. An empty value or `"default"` selects AES-256 when a password is present. `NoEncryption` disables encryption even when a password is set. Only file contents are encrypted. ZIP filenames and directory names remain visible.

Encryption runs while the archive is built. Verification reads and authenticates the encrypted contents before upload when `VerifyBackup` is enabled. Encrypted Deflate uses the encryption library's default compression level. Plain Deflate uses `CompressionLevel`. Set `Store` to disable compression in either mode.

Try this workflow and decrypt a backup archive so you know your restore solution works. The default macOS archive app may not open AES ZIPs. Use an AES-capable archive tool such as The Unarchiver, BetterZip or 7-Zip.
