package boost

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

// defaultConnection is the name agents use for the application's default
// database, the one DATABASE_URL configures.
const defaultConnection = "default"

type connectionInfo struct {
	Name    string `json:"name"`
	Driver  string `json:"driver"`
	URL     string `json:"url"`
	Default bool   `json:"default"`
}

type noInput struct{}

func databaseConnectionsTool() *mcp.Tool {
	return mcp.NewTool("database-connections",
		"List the application's database connections with their drivers. Pass a connection's name to database-schema or database-query to use it. Passwords and URL options are never shown.",
		databaseConnections,
		mcp.Title("Database connections"), mcp.ReadOnly(), mcp.Idempotent())
}

func databaseConnections(ctx context.Context, _ noInput) (*mcp.Response, error) {
	database := config.From(ctx).Database
	infos := []connectionInfo{describeConnection(defaultConnection, database.Connection, database.Default == "")}
	for _, name := range slices.Sorted(maps.Keys(database.Connections)) {
		infos = append(infos, describeConnection(name, database.Connections[name], database.Default == name))
	}

	return mcp.JSON(map[string]any{"connections": infos}), nil
}

func describeConnection(name string, connection config.Connection, isDefault bool) connectionInfo {
	driver, _, _ := strings.Cut(connection.URL, ":")

	return connectionInfo{Name: name, Driver: driver, URL: safeURL(connection.URL), Default: isDefault}
}

// safeURL returns raw without its password and query string, which can hold
// secrets such as sslpassword. A URL that doesn't parse is hidden entirely.
func safeURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "(hidden: the URL doesn't parse)"
	}
	safe := *u
	safe.RawQuery = ""
	safe.ForceQuery = false

	return safe.Redacted()
}

// onConnection returns ctx set to use the named connection, or an error for
// the agent when the application has no connection by that name. An empty
// name or "default" keeps ctx's own connection.
func onConnection(ctx context.Context, name string) (context.Context, *mcp.Response) {
	if name == "" || name == defaultConnection {
		return ctx, nil
	}
	if _, ok := config.From(ctx).Database.Connections[name]; !ok {
		return nil, mcp.Error(fmt.Sprintf("No database connection named %q. Call database-connections to list them.", name))
	}

	return db.Connection(ctx, name), nil
}
