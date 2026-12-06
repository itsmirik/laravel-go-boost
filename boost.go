// Package boost gives AI coding agents a view into a running Laravel for Go
// application: its database schema, routes, logs, last error, and the
// framework docs matched to its version. It is a port of laravel/boost's MCP
// tools, served by laravel-go-mcp.
//
// Serve it over stdio, for agents on your own machine, and only in local
// development:
//
//	mcp.New().Local("boost", boost.Server())
//
// Then run `go run . boost:install` to point your agents at it.
package boost

import mcp "github.com/itsmirik/laravel-go-mcp"

// Version is the server version agents see.
const Version = "0.4.0"

const instructions = `Laravel Boost inspects the Laravel for Go application you are working on.
Prefer these tools to guessing: read the database schema before writing queries or migrations,
list routes before linking to them, and check the last error and the logs when something fails.`

// Server returns Boost's MCP server with every tool.
func Server() *mcp.Server {
	return mcp.NewServer("Laravel Boost", Version).
		Instructions(instructions).
		Tools(
			applicationInfoTool(),
			absoluteURLTool(),
			browserLogsTool(),
			databaseConnectionsTool(),
			getConfigTool(),
			listConfigKeysTool(),
			databaseSchemaTool(),
			databaseQueryTool(),
			listRoutesTool(),
			lastErrorTool(),
			readLogEntriesTool(),
			recordRuleTool(),
			searchDocsTool(),
		)
}
