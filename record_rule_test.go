package boost_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"

	"github.com/itsmirik/laravel-go-mcp/mcptest"
)

// rulesApp connects to Boost's server in an application whose base path is
// a new directory.
func rulesApp(t *testing.T) (*mcptest.Client, string) {
	t.Helper()
	base := t.TempDir()
	client, _ := connect(t, func(options *laravel.Options) { options.Config.App.BasePath = base })

	return client, base
}

func record(client *mcptest.Client, glob, title, note string) *mcptest.ToolResult {
	return client.CallTool("record-rule", map[string]any{"glob": glob, "title": title, "note": note})
}

func TestRecordRuleCreatesARuleFileAndIndex(t *testing.T) {
	client, base := rulesApp(t)

	record(client, "handlers/posts/**", "Scope posts by tenant", "Every query filters by the current tenant.").
		AssertOk().
		AssertSee("Recorded rule in .ai/rules/posts.md: Scope posts by tenant.")

	want := "---\npaths:\n  - 'handlers/posts/**'\n---\n\n# Posts\n\n## Scope posts by tenant\nEvery query filters by the current tenant.\n"
	if got := read(t, filepath.Join(base, ".ai", "rules", "posts.md")); got != want {
		t.Fatalf("rule file:\n%s\nwant:\n%s", got, want)
	}
	index := read(t, filepath.Join(base, ".ai", "rules", "index.md"))
	if !strings.HasPrefix(index, "# Project Rules Index\n") || !strings.Contains(index, "| handlers/posts/** | .ai/rules/posts.md |") {
		t.Fatalf("index:\n%s", index)
	}
}

func TestRecordRuleAppendsToTheGlobsFile(t *testing.T) {
	client, base := rulesApp(t)
	record(client, "handlers/posts/**", "First", "One.").AssertOk()

	record(client, "handlers/posts/**", "Second", "Two.").AssertOk()

	got := read(t, filepath.Join(base, ".ai", "rules", "posts.md"))
	if !strings.HasSuffix(got, "## First\nOne.\n\n## Second\nTwo.\n") || strings.Count(got, "paths:") != 1 {
		t.Fatalf("rule file:\n%s", got)
	}
}

func TestRecordRuleGivesAnotherGlobItsOwnFile(t *testing.T) {
	client, base := rulesApp(t)
	record(client, "handlers/posts/**", "First", "One.").AssertOk()

	record(client, "api/posts/*.go", "Second", "Two.").AssertOk().AssertDontSee("posts.md:")

	index := read(t, filepath.Join(base, ".ai", "rules", "index.md"))
	if strings.Count(index, "| .ai/rules/") != 2 {
		t.Fatalf("index:\n%s", index)
	}
}

func TestRecordRuleUsesFilesWrittenByPHPBoost(t *testing.T) {
	client, base := rulesApp(t)
	path := filepath.Join(base, ".ai", "rules", "models.md")
	write(t, path, "---\npaths:\n  - app/Models/*.php\n---\n\n# Models\n\n## Old\nKept.\n")

	record(client, "app/Models/*.php", "New", "Added.").AssertOk().AssertSee(".ai/rules/models.md")

	if got := read(t, path); !strings.HasSuffix(got, "## Old\nKept.\n\n## New\nAdded.\n") {
		t.Fatalf("rule file:\n%s", got)
	}
}

func TestRecordRuleMakesAbsoluteGlobsRelative(t *testing.T) {
	client, base := rulesApp(t)

	record(client, filepath.Join(base, "models")+"/*.go", "Title", "Note.").AssertOk()

	if index := read(t, filepath.Join(base, ".ai", "rules", "index.md")); !strings.Contains(index, "| models/*.go |") {
		t.Fatalf("index:\n%s", index)
	}
}

func TestRecordRuleRejectsBlankFields(t *testing.T) {
	client, base := rulesApp(t)

	record(client, "models/*.go", "  ", "").AssertError().AssertSee("Missing or empty: title, note.")

	if _, err := os.Stat(filepath.Join(base, ".ai")); !os.IsNotExist(err) {
		t.Fatal("a rejected rule wrote files")
	}
}

func TestGuidelinesPointToProjectRules(t *testing.T) {
	app, base := installApp(t)

	install(app, "Claude Code").AssertSuccessful()

	if got := read(t, filepath.Join(base, "AGENTS.md")); !strings.Contains(got, ".ai/rules/index.md") || !strings.Contains(got, "`record-rule`") {
		t.Fatalf("guidelines don't mention project rules:\n%s", got)
	}
}
