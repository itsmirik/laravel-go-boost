# Laravel Boost for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/itsmirik/laravel-go-boost.svg)](https://pkg.go.dev/github.com/itsmirik/laravel-go-boost)
[![Tests](https://github.com/itsmirik/laravel-go-boost/actions/workflows/test.yml/badge.svg)](https://github.com/itsmirik/laravel-go-boost/actions/workflows/test.yml)

MCP tools that let AI coding agents such as Claude Code, Cursor, and Codex look inside your running [Laravel for Go](https://laravel.com/go) application. Agents can read its database schema, query the database, list its routes, read its logs and last error, and search the framework docs for the exact version you have installed.

It is a port of [laravel/boost](https://github.com/laravel/boost)'s MCP tools, served by [laravel-go-mcp](https://github.com/itsmirik/laravel-go-mcp). New Laravel for Go apps already ship `AGENTS.md` and agent skills. This package adds the live tools.

> [!WARNING]
> Laravel for Go is in beta, and so is this package. It is a community package, not affiliated with the Laravel team. Pin a version and expect changes before v1.

## Installation

```shell
go get github.com/itsmirik/laravel-go-boost
```

Requires Go 1.27 and Laravel for Go v0.1.

Add Boost's package, and serve its MCP server over stdio, in `bootstrap/app.go`:

```go
import (
	boost "github.com/itsmirik/laravel-go-boost"
	mcp "github.com/itsmirik/laravel-go-mcp"
)

laravel.Options{
	Packages: []laravel.Package{
		boost.New(),
		mcp.New().Local("boost", boost.Server()),
	},
}
```

If you already serve your own MCP servers, add `.Local("boost", boost.Server())` to your existing `mcp.New()` instead of adding a second one.

Serve Boost with `Local` only. Never use `Web`: `database-query` reads any data in your database.

## Connecting your agent

Run `boost:install` from your application's directory:

```shell
go run . boost:install
```

It asks which agents to configure, preselecting those your project or machine uses, and which features to install:

- **MCP server configuration**: lists Boost's server as `laravel-boost` in each agent's MCP configuration, started with `go run . mcp:start boost`. Other servers and settings in those files are kept.
- **AI guidelines**: adds a `<laravel-boost-guidelines>` block to `AGENTS.md` telling agents when to use each tool. New Laravel for Go applications' `CLAUDE.md` imports `AGENTS.md`, and they already ship agent skills, so Boost adds only what's missing. Running it again replaces the block.

Choices are saved in `boost.json`. After upgrading Boost, run `go run . boost:update` to rewrite the guidelines block with the new version's guidance; it leaves MCP configuration alone. Skip the questions with `--mcp`, `--guidelines` and `-n`, which configures the detected agents. Pass `--handle` if you installed the server under another name than `boost`.

| Agent | MCP configuration |
| --- | --- |
| Amp | `.amp/settings.json` |
| Antigravity | `.agents/mcp_config.json` |
| Claude Code | `.mcp.json` |
| Codex | `.codex/config.toml` |
| Cursor | `.cursor/mcp.json` |
| GitHub Copilot | `.vscode/mcp.json` |
| Grok Build | `.grok/config.toml` |
| Junie | `.junie/mcp/mcp.json` |
| Kiro | `.kiro/settings/mcp.json` |
| OpenCode | `opencode.json` or `opencode.jsonc` |
| Pi | `.pi/mcp.json` |
| Zed | `.zed/settings.json` |

A JSON file with comments is never rewritten: `boost:install` prints the entry to add by hand and exits with an error.

Agents run `go run .`, not the `laravel` command: on many machines `laravel` is PHP's Laravel installer, which can't run a Go application's commands.

## Tools

| Tool | What it does |
|---|---|
| `application-info` | App name, environment, Go and Laravel for Go versions, database driver, and every Go module it's built with |
| `browser-logs` | Console errors, warnings, and uncaught exceptions from pages open in a browser (local only) |
| `database-connections` | The default and named connections, with their drivers. Passwords and URL options are never shown |
| `database-schema` | Every table with its columns, or one table with its indexes and foreign keys |
| `database-query` | Runs one read-only statement and returns up to 1,000 rows as JSON |
| `list-routes` | Routes with methods, URIs, names, handlers, and middleware, filtered by method, path, or name |
| `get-absolute-url` | The absolute URL for a path or a named route |
| `get-config` | Config values by dot key, such as `app.url` or `database`. Secrets are hidden |
| `list-config-keys` | Every config key in dot notation, without values |
| `last-error` | The newest error-level entry in the log files |
| `read-log-entries` | The newest log entries, oldest first |
| `record-rule` | Records a team rule in `.ai/rules`, by glob, when the user asks. Same format as laravel/boost, so PHP and Go projects share it |
| `search-docs` | Searches the Laravel for Go docs that match the installed framework version |

`database-schema` and `database-query` take an optional `connection` to use a named connection from `database-connections`.

### How `database-query` stays read-only

It accepts one statement that starts with `SELECT`, `WITH`, `EXPLAIN`, `SHOW`, `DESCRIBE`, `PRAGMA` (without `=`), or `VALUES`. Every statement also runs in a transaction that is always rolled back. A write that gets past the keyword check, such as `WITH x AS (...) DELETE FROM users`, is still undone.

### Config

`get-config` shows the application's `config.Config` as dot keys, such as `database.connections.reporting.url`. Values under keys named like a secret show as `(hidden)` when set. That covers `key`, `secret`, `token`, `password`, `credentials`, `headers` and `dsn`, so `app.key`, `slack.bot_token` and `tracing.headers` are hidden. URLs lose their password and query string.

### Browser logs

In local development (`APP_ENV=local`), `boost.New()` adds a small script to every HTML page that the web middleware serves, including rendered views. The script sends the page's `console.error` and `console.warn` calls, uncaught errors, and unhandled promise rejections to `POST /_boost/browser-logs`. They're written to `storage/logs/browser.log`, and `browser-logs` reads them. Outside local development, neither the script nor the route exists.

### Logs

`last-error` and `read-log-entries` read the daily channel's files in `storage/logs`. Enable that channel in development:

```shell
LOG_CHANNEL=stderr,daily
```

Both text and JSON log formats work.

### Docs

`search-docs` reads the `docs` folder of the `go.laravel.com` version your application is built with, from Go's module cache. It also follows a local `replace` directive.

### Not ported

- `list-artisan-commands`: Laravel for Go doesn't let packages read the command list, and agents can run `go run . list` themselves.
- `tinker`: Go has no REPL to run code inside the application.
- Agent skills and third-party package guidelines: new Laravel for Go applications already ship seven agent skills in `.agents/skills/`.

## Testing

Test your own tools next to Boost's with laravel-go-mcp's `mcptest` package:

```go
client := mcptest.Connect(t, app.Context(), boost.Server())

client.CallTool("database-schema", map[string]any{"table": "users"}).
	AssertOk().
	AssertSee(`"name":"email"`)
```

## Example

[`examples/app`](examples/app) is a minimal application with Boost installed:

```shell
APP_ENV=local DATABASE_URL=sqlite:boost-example.db LOG_CHANNEL=stderr,daily go run ./examples/app mcp:start boost
```

To try `browser-logs`, serve it with the same variables and `serve`, then open the home page, whose scripts fail on purpose.

## License

MIT
