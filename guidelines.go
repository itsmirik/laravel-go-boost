package boost

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	guidelinesOpen  = "<laravel-boost-guidelines>"
	guidelinesClose = "</laravel-boost-guidelines>"
)

// guidelinesText tells agents how to use Boost's tools in a Laravel for Go
// application, as laravel/boost's core guidelines do in PHP. {console} is how
// to run a console command, such as `laravel` or `go run .`.
const guidelinesText = `# Laravel Boost

## Tools
- Laravel Boost is an MCP server with tools designed for this application. Prefer them to shell commands or reading files.
- Use ` + "`application-info`" + ` first to learn the Go, framework and database versions.
- Use ` + "`database-schema`" + ` before writing migrations, models or queries, and ` + "`database-query`" + ` for read-only SQL instead of writing throwaway code.
- Use ` + "`list-routes`" + ` before linking to or changing routes, and ` + "`get-absolute-url`" + ` for the correct scheme, host and port before sharing a URL with the user.
- Use ` + "`get-config`" + ` and ` + "`list-config-keys`" + ` to read configuration instead of guessing from the environment.
- When something fails, check ` + "`last-error`" + `, ` + "`read-log-entries`" + ` and, for pages, ` + "`browser-logs`" + `. Only recent entries matter.

## Searching Documentation (IMPORTANT)
- Use ` + "`search-docs`" + ` before changes that depend on Laravel for Go APIs, behavior or configuration. It searches the docs bundled with the exact framework version in go.mod, which beat memory and the web while the framework moves fast.
- Search by topic, such as "route model binding" or "queue retries", and search again with other words when results miss.

## Project Rules
- This project may keep committed, area-grouped rules in ` + "`.ai/rules`" + `. Before you plan or edit a file, open ` + "`.ai/rules/index.md`" + ` when it exists, read every rule file whose globs cover the paths in scope, and grep ` + "`.ai/rules`" + ` for keywords a path match would miss. If ` + "`.ai/rules`" + ` doesn't exist, continue without it.
- Use ` + "`record-rule`" + ` only when the user explicitly asks to record or remember a rule for the team.

## Console
- Run the application's commands with ` + "`{console}`" + `, such as ` + "`{console} route:list`" + `. Use ` + "`{console} list`" + ` to discover commands and ` + "`{console} <command> --help`" + ` for their options.
`

// guidelinesBlock is the block Boost keeps in an agent's guidelines file.
func guidelinesBlock(console string) string {
	return guidelinesOpen + "\n" + strings.ReplaceAll(guidelinesText, "{console}", console) + guidelinesClose + "\n"
}

// writeGuidelines puts block in the Markdown file at path, replacing the
// block Boost wrote before and keeping everything else.
func writeGuidelines(path, block string) error {
	data, err := readOptional(path)
	if err != nil {
		return err
	}
	content := string(data)
	start := strings.Index(content, guidelinesOpen)
	end := strings.Index(content, guidelinesClose)
	switch {
	case start >= 0 && end > start:
		content = content[:start] + block + strings.TrimPrefix(content[end+len(guidelinesClose):], "\n")
	case strings.TrimSpace(content) == "":
		content = block
	default:
		content = strings.TrimRight(content, "\n") + "\n\n" + block
	}

	return writeFile(path, []byte(content))
}

// guidelinesFiles are the files that hold the guidelines for the chosen
// agents in the project at base. New Laravel for Go applications keep
// guidelines in AGENTS.md, which their CLAUDE.md imports; a CLAUDE.md that
// doesn't import it gets the guidelines as well.
func guidelinesFiles(base string, chosen []agent) []string {
	files := []string{filepath.Join(base, "AGENTS.md")}
	for _, a := range chosen {
		if a.id != "claude_code" {
			continue
		}
		claude, err := os.ReadFile(filepath.Join(base, "CLAUDE.md"))
		if err == nil && !strings.Contains(string(claude), "@AGENTS.md") {
			files = append(files, filepath.Join(base, "CLAUDE.md"))
		}
	}

	return files
}
