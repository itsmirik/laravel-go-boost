package boost_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateRequiresInstall(t *testing.T) {
	app, _ := installApp(t)

	app.Command("boost:update").AssertFailed().AssertErrorOutputContains("boost:install")
}

func TestUpdateRewritesStaleGuidelines(t *testing.T) {
	app, base := installApp(t)
	install(app, "Claude Code").AssertSuccessful()
	path := filepath.Join(base, "AGENTS.md")
	stale := strings.Replace(read(t, path), "search-docs", "old-tool", 1)
	write(t, path, "# Mine\n\n"+stale)

	app.Command("boost:update").AssertSuccessful()

	got := read(t, path)
	if !strings.HasPrefix(got, "# Mine\n") || strings.Contains(got, "old-tool") || strings.Count(got, "<laravel-boost-guidelines>") != 1 {
		t.Fatalf("AGENTS.md after update:\n%s", got)
	}
}

func TestUpdateLeavesMCPConfigurationAlone(t *testing.T) {
	app, base := installApp(t)
	install(app, "Claude Code").AssertSuccessful()
	path := filepath.Join(base, ".mcp.json")
	write(t, path, `{"mine": true}`)

	app.Command("boost:update").AssertSuccessful()

	if got := read(t, path); got != `{"mine": true}` {
		t.Fatalf(".mcp.json changed: %s", got)
	}
}

func TestUpdateWithoutGuidelinesDoesNothing(t *testing.T) {
	app, base := installApp(t)
	app.Command("boost:install --mcp", laraveltestAnswerAgents("Claude Code")).AssertSuccessful()

	app.Command("boost:update").AssertSuccessful()

	if _, err := os.Stat(filepath.Join(base, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("update wrote guidelines that weren't installed: %v", err)
	}
}
