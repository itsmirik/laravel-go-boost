package boost

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

const (
	browserLogsPath = "/_boost/browser-logs"
	browserLogFile  = "browser.log"
	// maxBrowserEntries and maxBrowserMessage bound what one page can write
	// in one report.
	maxBrowserEntries = 50
	maxBrowserMessage = 4000
)

// browserLevels are the levels a page may report; anything else is logged
// as "log".
var browserLevels = []string{"error", "warn", "info", "log", "debug"}

const browserLogsOffMessage = "Browser logging only runs in local development: set APP_ENV=local, install boost.New(), and reload the page."

// browserLoggerScript sends the page's console errors and warnings, uncaught
// errors, and unhandled promise rejections to the application in batches.
const browserLoggerScript = `<script data-boost>(() => {
  const queue = [];
  let timer;
  const flush = () => {
    timer = undefined;
    const logs = queue.splice(0);
    if (logs.length) fetch(%q, {method: "POST", keepalive: true, headers: {"Content-Type": "application/json"}, body: JSON.stringify({logs})}).catch(() => {});
  };
  const text = (value) => value instanceof Error ? (value.stack || String(value)) : typeof value === "string" ? value : (() => { try { return JSON.stringify(value); } catch { return String(value); } })();
  const report = (level, args) => {
    queue.push({level, message: Array.from(args, text).join(" "), url: location.href});
    timer ??= setTimeout(flush, 300);
  };
  for (const level of ["error", "warn"]) {
    const original = console[level];
    console[level] = (...args) => { report(level, args); original.apply(console, args); };
  }
  addEventListener("error", (event) => report("error", [event.error || event.message]));
  addEventListener("unhandledrejection", (event) => report("error", ["Unhandled rejection:", event.reason]));
})();</script>`

type browserEntry struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	URL     string `json:"url,omitempty"`
}

type browserLogLine struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
	URL     string `json:"url,omitempty"`
}

// browserLogger injects [browserLoggerScript] into HTML pages. It adds its
// work as a Then hook so it runs after views, which render in their own
// hooks, have filled the body.
type browserLogger struct{}

func (browserLogger) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).Then(func(_ *web.Request, res *web.Response) error {
		res.Body = withBrowserLogger(res.Header.Get("Content-Type"), res.Body)

		return nil
	})
}

// withBrowserLogger returns body with the browser logger before </head>
// when it is an HTML page with a head, and body unchanged otherwise.
func withBrowserLogger(contentType string, body []byte) []byte {
	head := bytes.Index(body, []byte("</head>"))
	if !strings.HasPrefix(contentType, "text/html") || head == -1 {
		return body
	}
	script := fmt.Sprintf(browserLoggerScript, browserLogsPath)

	return slices.Concat(body[:head], []byte(script), body[head:])
}

// receiveBrowserLogs appends a page's report to storage/logs/browser.log.
func receiveBrowserLogs(r *web.Request) *web.Response {
	var report struct {
		Logs []browserEntry `json:"logs"`
	}
	if err := r.JSONInto(&report); err != nil {
		return web.Fail(err)
	}
	var lines bytes.Buffer
	now := time.Now().UTC().Format(time.RFC3339)
	for _, entry := range report.Logs[:min(len(report.Logs), maxBrowserEntries)] {
		line, err := json.Marshal(toLogLine(entry, now))
		if err != nil {
			return web.Fail(err)
		}
		lines.Write(append(line, '\n'))
	}
	if err := appendFile(browserLogPath(config.From(r.Context())), lines.Bytes()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func toLogLine(entry browserEntry, now string) browserLogLine {
	level := entry.Level
	if !slices.Contains(browserLevels, level) {
		level = "log"
	}

	return browserLogLine{Time: now, Level: level, Message: truncate(entry.Message, maxBrowserMessage), URL: truncate(entry.URL, maxBrowserMessage)}
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}

	return strings.ToValidUTF8(s[:limit], "") + "…"
}

func appendFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating the logs directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opening the browser log: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()

		return fmt.Errorf("writing the browser log: %w", err)
	}

	return file.Close()
}

func browserLogPath(cfg *config.Config) string {
	return cfg.App.StoragePath("logs", browserLogFile)
}

type browserLogsInput struct {
	Entries int `json:"entries,omitempty" jsonschema:"How many of the newest entries to return, 1 to 200. Defaults to 20."`
}

func (in *browserLogsInput) Rules() validation.Rules {
	return validation.For(in, rule.Field(&in.Entries, rule.Min(0), rule.Max(maxLogEntries)))
}

func browserLogsTool() *mcp.Tool {
	return mcp.NewTool("browser-logs",
		"Read the newest console errors, warnings, and uncaught exceptions from pages open in a browser, oldest first. Works in local development with Boost's package installed.",
		browserLogs,
		mcp.Title("Browser logs"), mcp.ReadOnly())
}

func browserLogs(ctx context.Context, in browserLogsInput) (*mcp.Response, error) {
	state, rejected := installedOn(ctx)
	if rejected != nil {
		return rejected, nil
	}
	if !state.browserLogs {
		return mcp.Error(browserLogsOffMessage), nil
	}
	path := browserLogPath(config.From(ctx))
	if _, err := os.Stat(path); err != nil {
		return mcp.Text("No browser logs yet. Open a page of the application in a browser."), nil
	}
	entries, err := newestEntries([]string{path}, cmp.Or(in.Entries, defaultLogEntries), func(string) bool { return true })
	if err != nil {
		return nil, err
	}

	return mcp.Text(strings.Join(entries, "\n")), nil
}
