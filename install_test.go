package boost_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	boost "github.com/itsmirik/laravel-go-boost"
)

const (
	agentsQuestion   = "Which AI agents would you like to configure?"
	featuresQuestion = "Which Boost features would you like to configure?"
)

// installApp returns an application with Boost's package whose base path is
// a new directory, and a PATH holding nothing, so no agent is detected on the
// machine and the MCP command falls back to `go run .`.
func installApp(t *testing.T) (*laraveltest.Client, string) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	options := laravel.Options{Config: laraveltest.Config(), Packages: []laravel.Package{boost.New()}}
	options.Config.App.BasePath = base

	return laraveltest.New(t, options), base
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}

	return string(data)
}

func decode(t *testing.T, path string) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal([]byte(read(t, path)), &value); err != nil {
		t.Fatalf("decoding %s: %v", path, err)
	}

	return value
}

// server returns the laravel-boost entry under key in the JSON file at path.
func server(t *testing.T, path, key string) map[string]any {
	t.Helper()
	servers, ok := decode(t, path)[key].(map[string]any)
	if !ok {
		t.Fatalf("%s has no %q object:\n%s", path, key, read(t, path))
	}
	entry, ok := servers["laravel-boost"].(map[string]any)
	if !ok {
		t.Fatalf("%s has no laravel-boost server:\n%s", path, read(t, path))
	}

	return entry
}

func laraveltestAnswerAgents(agents string) laraveltest.CommandOption {
	return laraveltest.Answer(agentsQuestion, agents)
}

func install(app *laraveltest.Client, agents string, options ...string) *laraveltest.CommandResult {
	return app.Command(strings.Join(append([]string{"boost:install", "--mcp", "--guidelines"}, options...), " "),
		laraveltest.Answer(agentsQuestion, agents))
}

func TestInstallWritesClaudeCodeMCPConfig(t *testing.T) {
	app, base := installApp(t)

	install(app, "Claude Code").AssertSuccessful()

	entry := server(t, filepath.Join(base, ".mcp.json"), "mcpServers")
	if entry["command"] != "go" || !slices.Equal(toStrings(entry["args"]), []string{"run", ".", "mcp:start", "boost"}) {
		t.Fatalf("server = %v", entry)
	}
}

// TestInstallIgnoresALaravelCommandOnPath guards against PHP's Laravel
// installer, also named laravel, which can't run a Go application's commands.
func TestInstallIgnoresALaravelCommandOnPath(t *testing.T) {
	app, base := installApp(t)
	bin := os.Getenv("PATH")
	write(t, filepath.Join(bin, "laravel"), "#!/bin/sh\n")
	if err := os.Chmod(filepath.Join(bin, "laravel"), 0o755); err != nil {
		t.Fatal(err)
	}

	install(app, "Claude Code", "--handle=tools").AssertSuccessful()

	entry := server(t, filepath.Join(base, ".mcp.json"), "mcpServers")
	if entry["command"] != "go" || !slices.Equal(toStrings(entry["args"]), []string{"run", ".", "mcp:start", "tools"}) {
		t.Fatalf("server = %v", entry)
	}
	if !strings.Contains(read(t, filepath.Join(base, "AGENTS.md")), "`go run . route:list`") {
		t.Fatal("guidelines don't run commands with go run")
	}
}

func TestInstallWritesEachAgentsFormat(t *testing.T) {
	app, base := installApp(t)

	install(app, "Cursor, GitHub Copilot, Amp, OpenCode, Zed, Junie, Kiro").AssertSuccessful()

	server(t, filepath.Join(base, ".cursor", "mcp.json"), "mcpServers")
	server(t, filepath.Join(base, ".vscode", "mcp.json"), "servers")
	server(t, filepath.Join(base, ".amp", "settings.json"), "amp.mcpServers")
	server(t, filepath.Join(base, ".zed", "settings.json"), "context_servers")
	server(t, filepath.Join(base, ".junie", "mcp", "mcp.json"), "mcpServers")
	server(t, filepath.Join(base, ".kiro", "settings", "mcp.json"), "mcpServers")
	opencode := server(t, filepath.Join(base, "opencode.json"), "mcp")
	if opencode["type"] != "local" || opencode["enabled"] != true ||
		!slices.Equal(toStrings(opencode["command"]), []string{"go", "run", ".", "mcp:start", "boost"}) {
		t.Fatalf("opencode server = %v", opencode)
	}
}

func TestInstallWritesCodexTOML(t *testing.T) {
	app, base := installApp(t)
	path := filepath.Join(base, ".codex", "config.toml")
	write(t, path, "model = \"gpt-5\"\n\n[mcp_servers.laravel-boost]\ncommand = \"old\"\n\n[mcp_servers.other]\ncommand = \"keep\"\n")

	install(app, "Codex").AssertSuccessful()

	got := read(t, path)
	for _, want := range []string{`model = "gpt-5"`, "[mcp_servers.other]", `command = "keep"`, "[mcp_servers.laravel-boost]", `command = "go"`, `args = ["run", ".", "mcp:start", "boost"]`} {
		if !strings.Contains(got, want) {
			t.Fatalf("config.toml lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, `"old"`) || strings.Count(got, "[mcp_servers.laravel-boost]") != 1 {
		t.Fatalf("old server entry kept:\n%s", got)
	}
}

func TestInstallKeepsOtherServersAndKeyOrder(t *testing.T) {
	app, base := installApp(t)
	path := filepath.Join(base, ".mcp.json")
	write(t, path, `{"zeta": 1, "mcpServers": {"other": {"command": "x"}}, "alpha": true}`)

	install(app, "Claude Code").AssertSuccessful()

	got := read(t, path)
	if !strings.Contains(got, `"other"`) || !strings.Contains(got, "laravel-boost") {
		t.Fatalf(".mcp.json lost a server:\n%s", got)
	}
	if strings.Index(got, `"zeta"`) > strings.Index(got, `"mcpServers"`) || strings.Index(got, `"mcpServers"`) > strings.Index(got, `"alpha"`) {
		t.Fatalf(".mcp.json keys were reordered:\n%s", got)
	}
}

func TestInstallLeavesFilesWithCommentsAlone(t *testing.T) {
	app, base := installApp(t)
	path := filepath.Join(base, ".zed", "settings.json")
	original := "{\n  // my settings\n  \"theme\": \"One Dark\"\n}\n"
	write(t, path, original)

	install(app, "Zed").
		AssertFailed().
		AssertErrorOutputContains(".zed/settings.json").
		AssertErrorOutputContains(`"laravel-boost"`)

	if got := read(t, path); got != original {
		t.Fatalf("settings with comments were changed:\n%s", got)
	}
}

func TestInstallWritesGuidelinesOnce(t *testing.T) {
	app, base := installApp(t)
	path := filepath.Join(base, "AGENTS.md")
	write(t, path, "# My app\n\nOur conventions.\n")

	install(app, "Claude Code").AssertSuccessful()
	install(app, "Claude Code").AssertSuccessful()

	got := read(t, path)
	if !strings.HasPrefix(got, "# My app\n\nOur conventions.\n") {
		t.Fatalf("existing guidelines changed:\n%s", got)
	}
	if strings.Count(got, "<laravel-boost-guidelines>") != 1 || !strings.Contains(got, "`search-docs`") || !strings.Contains(got, "`database-schema`") {
		t.Fatalf("guidelines block:\n%s", got)
	}
}

func TestInstallOnlyMCPLeavesGuidelinesAlone(t *testing.T) {
	app, base := installApp(t)

	app.Command("boost:install --mcp", laraveltest.Answer(agentsQuestion, "Claude Code")).AssertSuccessful()

	if _, err := os.Stat(filepath.Join(base, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("AGENTS.md was written: %v", err)
	}
}

func TestInstallAsksForFeaturesWithoutFlags(t *testing.T) {
	app, base := installApp(t)

	app.Command("boost:install",
		laraveltest.Answer(featuresQuestion, "MCP server configuration"),
		laraveltest.Answer(agentsQuestion, "Claude Code"),
	).AssertSuccessful()

	server(t, filepath.Join(base, ".mcp.json"), "mcpServers")
	if _, err := os.Stat(filepath.Join(base, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatal("guidelines were written without being chosen")
	}
}

func TestInstallPreselectsAgentsUsedInTheProject(t *testing.T) {
	app, base := installApp(t)
	write(t, filepath.Join(base, ".cursor", "rules.md"), "")
	write(t, filepath.Join(base, "CLAUDE.md"), "@AGENTS.md\n")

	app.Command("boost:install --mcp").AssertSuccessful()

	server(t, filepath.Join(base, ".mcp.json"), "mcpServers")
	server(t, filepath.Join(base, ".cursor", "mcp.json"), "mcpServers")
}

func TestInstallRecordsChoicesInBoostJSON(t *testing.T) {
	app, base := installApp(t)

	install(app, "Claude Code, Codex").AssertSuccessful()

	got := decode(t, filepath.Join(base, "boost.json"))
	if !slices.Equal(toStrings(got["agents"]), []string{"claude_code", "codex"}) ||
		got["mcp"] != true || got["guidelines"] != true || got["handle"] != "boost" {
		t.Fatalf("boost.json = %v", got)
	}
}

func TestInstallFailsWithoutAgents(t *testing.T) {
	app, _ := installApp(t)

	app.Command("boost:install --mcp").AssertFailed().AssertErrorOutputContains("agent")
}

func toStrings(value any) []string {
	items, _ := value.([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, _ := item.(string)
		out = append(out, s)
	}

	return out
}
