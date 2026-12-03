package backup

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/console"
)

type command struct {
	operation string
	options   RunOptions
	isolated  bool
	timeout   int
}

func (c *command) Name() string { return "backup:" + c.operation }
func (c *command) Description() string {
	switch c.operation {
	case "run":
		return "Back up application files and databases"
	case "clean":
		return "Clean up old backups"
	case "monitor":
		return "Monitor the health of all backups"
	default:
		return "List all monitored backups"
	}
}

func (c *command) Flags(flags *flag.FlagSet) {
	c.options = RunOptions{}
	flags.StringVar(&c.options.Profile, "config", "", "Use a named configuration profile")
	flags.BoolVar(&c.options.DisableNotifications, "disable-notifications", false, "Disable notifications for this operation")
	flags.BoolVar(&c.isolated, "isolated", false, "Run only when the shared backup lock is available")
	if c.operation == "run" || c.operation == "clean" {
		flags.IntVar(&c.options.Tries, "tries", 0, "Override configured retry attempts")
	}
	if c.operation != "run" {
		return
	}
	flags.BoolVar(&c.options.OnlyDB, "only-db", false, "Back up only databases")
	flags.BoolVar(&c.options.OnlyFiles, "only-files", false, "Back up only files")
	flags.StringVar(&c.options.OnlyToDisk, "only-to-disk", "", "Write to only this configured disk")
	flags.StringVar(&c.options.Filename, "filename", "", "Set the archive filename")
	flags.StringVar(&c.options.FilenameSuffix, "filename-suffix", "", "Append a suffix to the archive filename")
	flags.StringVar(&c.options.DestinationPath, "destination-path", "", "Override the destination directory")
	flags.IntVar(&c.timeout, "timeout", 0, "Cancel the backup after this many seconds")
	flags.Func("exclude", "Exclude a path or glob, may be repeated", func(value string) error { c.options.Exclude = append(c.options.Exclude, value); return nil })
	flags.Func("db-name", "Select a database connection, may be repeated", func(value string) error { c.options.DBNames = append(c.options.DBNames, value); return nil })
}

func (c *command) Run(ctx context.Context, output *console.Console) error {
	run := func(ctx context.Context) error {
		service := From(ctx)
		var value any
		var err error
		switch c.operation {
		case "run":
			c.options.Timeout = time.Duration(c.timeout) * time.Second
			value, err = service.Run(ctx, c.options)
		case "clean":
			err = service.Clean(ctx, CleanOptions{Profile: c.options.Profile, Tries: c.options.Tries, DisableNotifications: c.options.DisableNotifications})
			value = "Cleanup completed"
		case "monitor":
			value, err = service.Monitor(ctx, c.options.Profile, c.options.DisableNotifications)
		case "list":
			value, err = service.Statuses(ctx, c.options.Profile)
		}
		if value != nil {
			data, encodingErr := json.Marshal(value, jsontext.WithIndent("  "))
			if encodingErr != nil {
				return encodingErr
			}
			output.Line(string(data))
		}
		return err
	}
	if !c.isolated {
		return run(ctx)
	}
	acquired, err := cache.Lock(ctx, "spatie.backup", 24*time.Hour).Run(ctx, run)
	if err == nil && !acquired {
		output.Line("Another backup command is already running")
	}
	return err
}
