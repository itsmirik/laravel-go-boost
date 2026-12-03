package boost

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

const (
	defaultLogEntries = 20
	maxLogEntries     = 200
	// maxLogLine is the longest log line read; slog writes one entry per
	// line, and a stack trace in an attribute can make a line long.
	maxLogLine = 1 << 20
)

const noDailyChannelMessage = "The application doesn't write logs to files. Add daily to LOG_CHANNEL, such as LOG_CHANNEL=stderr,daily, then reproduce the problem."

type readLogEntriesInput struct {
	Entries int `json:"entries,omitempty" jsonschema:"How many of the newest entries to return, 1 to 200. Defaults to 20."`
}

func (in *readLogEntriesInput) Rules() validation.Rules {
	return validation.For(in, rule.Field(&in.Entries, rule.Min(0), rule.Max(maxLogEntries)))
}

func readLogEntriesTool() *mcp.Tool {
	return mcp.NewTool("read-log-entries",
		"Read the newest entries from the application's daily log files, oldest first. Use it to see what happened around a failure.",
		readLogEntries,
		mcp.Title("Read log entries"), mcp.ReadOnly())
}

func lastErrorTool() *mcp.Tool {
	return mcp.NewTool("last-error",
		"Read the newest error-level entry from the application's daily log files. Call it first when a request, job, or command has failed.",
		lastError,
		mcp.Title("Last error"), mcp.ReadOnly())
}

func readLogEntries(ctx context.Context, in readLogEntriesInput) (*mcp.Response, error) {
	files, rejected := logFiles(ctx)
	if rejected != nil {
		return rejected, nil
	}
	count := in.Entries
	if count == 0 {
		count = defaultLogEntries
	}
	entries, err := newestEntries(files, count, func(string) bool { return true })
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return mcp.Text("No log entries yet."), nil
	}

	return mcp.Text(strings.Join(entries, "\n")), nil
}

func lastError(ctx context.Context, _ noInput) (*mcp.Response, error) {
	files, rejected := logFiles(ctx)
	if rejected != nil {
		return rejected, nil
	}
	entries, err := newestEntries(files, 1, isErrorEntry)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return mcp.Text("No errors in the log files."), nil
	}

	return mcp.Text(entries[0]), nil
}

// logFiles returns the daily channel's files, newest first, or an error for
// the agent when the application doesn't log to files.
func logFiles(ctx context.Context) ([]string, *mcp.Response) {
	cfg := config.From(ctx)
	if !slices.ContainsFunc(cfg.Log.Channels, func(c config.LogChannel) bool { return c.Name == "daily" }) {
		return nil, mcp.Error(noDailyChannelMessage)
	}
	// Daily files are named laravel-YYYY-MM-DD.log, so names sort by date.
	files, _ := filepath.Glob(filepath.Join(cfg.App.StoragePath("logs"), "laravel-[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9].log"))
	slices.Sort(files)
	slices.Reverse(files)

	return files, nil
}

// newestEntries returns up to count of the newest lines that keep accepts,
// oldest first, reading files newest first until it has enough.
func newestEntries(files []string, count int, keep func(line string) bool) ([]string, error) {
	var entries []string
	for _, file := range files {
		lines, err := matchingLines(file, keep)
		if err != nil {
			return nil, err
		}
		need := count - len(entries)
		entries = slices.Concat(lines[max(0, len(lines)-need):], entries)
		if len(entries) == count {
			break
		}
	}

	return entries, nil
}

func matchingLines(path string, keep func(line string) bool) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening log file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLogLine)
	for scanner.Scan() {
		if line := scanner.Text(); strings.TrimSpace(line) != "" && keep(line) {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading log file %s: %w", path, err)
	}

	return lines, nil
}

// isErrorEntry reports whether line is an error-level entry, written in the
// json format ("level":"error") or the text format (level=ERROR).
func isErrorEntry(line string) bool {
	if strings.HasPrefix(line, "{") {
		var entry struct {
			Level string `json:"level"`
		}

		return json.Unmarshal([]byte(line), &entry) == nil && strings.EqualFold(entry.Level, "error")
	}

	return strings.HasPrefix(line, "level=ERROR") || strings.Contains(line, " level=ERROR")
}
