package boost_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/itsmirik/laravel-go-mcp/mcptest"
)

// textOf joins the text parts of a tool's answer.
func textOf(result *mcptest.ToolResult) string {
	var b strings.Builder
	for _, content := range result.Content() {
		if text, ok := content.(*sdk.TextContent); ok {
			b.WriteString(text.Text)
		}
	}

	return b.String()
}

// withDailyLogs logs to daily files under a temporary base path and writes
// each fixture, keyed by date, as that day's log file.
func withDailyLogs(t *testing.T, days map[string][]string) func(options *laravel.Options) {
	t.Helper()
	base := t.TempDir()
	logs := filepath.Join(base, "storage", "logs")
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	for day, lines := range days {
		path := filepath.Join(logs, "laravel-"+day+".log")
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return func(options *laravel.Options) {
		options.Config.App.BasePath = base
		options.Config.Log.Channels = []config.LogChannel{{Name: "daily"}}
		options.Config.Log.Format = "text"
	}
}

var twoDaysOfLogs = map[string][]string{
	"2020-01-01": {
		`time=2020-01-01T09:00:00Z level=INFO msg="old info"`,
		`time=2020-01-01T09:01:00Z level=ERROR msg="old failure" error="disk full"`,
	},
	"2020-01-02": {
		`{"time":"2020-01-02T10:00:00Z","level":"error","message":"payment failed","order":42}`,
		`{"time":"2020-01-02T10:01:00Z","level":"info","message":"newest info"}`,
	},
}

func TestReadLogEntriesReturnsTheNewestEntriesInOrder(t *testing.T) {
	client, _ := connect(t, withDailyLogs(t, twoDaysOfLogs))

	result := client.CallTool("read-log-entries", map[string]any{"entries": 2}).AssertOk()

	result.AssertSee("payment failed").AssertSee("newest info").AssertDontSee("old failure")
	text := textOf(result)
	if strings.Index(text, "payment failed") > strings.Index(text, "newest info") {
		t.Fatalf("entries are not oldest first:\n%s", text)
	}
}

func TestReadLogEntriesReadsOlderFilesWhenNeeded(t *testing.T) {
	client, _ := connect(t, withDailyLogs(t, twoDaysOfLogs))

	client.CallTool("read-log-entries", map[string]any{"entries": 4}).
		AssertOk().
		AssertSee("old info").
		AssertSee("newest info")
}

func TestLastErrorReturnsTheNewestErrorInEitherFormat(t *testing.T) {
	client, _ := connect(t, withDailyLogs(t, twoDaysOfLogs))

	client.CallTool("last-error", nil).
		AssertOk().
		AssertSee("payment failed").
		AssertDontSee("old failure")
}

func TestLastErrorReadsTextLines(t *testing.T) {
	client, _ := connect(t, withDailyLogs(t, map[string][]string{"2020-01-01": twoDaysOfLogs["2020-01-01"]}))

	client.CallTool("last-error", nil).
		AssertOk().
		AssertSee("old failure").
		AssertSee("disk full")
}

func TestLastErrorSaysWhenThereIsNone(t *testing.T) {
	client, _ := connect(t, withDailyLogs(t, map[string][]string{"2020-01-01": {`time=2020-01-01T09:00:00Z level=INFO msg="fine"`}}))

	client.CallTool("last-error", nil).
		AssertOk().
		AssertSee("No errors")
}

func TestLogToolsNeedTheDailyChannel(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("read-log-entries", nil).AssertError().AssertSee("LOG_CHANNEL")
	client.CallTool("last-error", nil).AssertError().AssertSee("LOG_CHANNEL")
}
