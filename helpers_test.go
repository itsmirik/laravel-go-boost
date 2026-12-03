package boost_test

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	boost "github.com/itsmirik/laravel-go-boost"
	"github.com/itsmirik/laravel-go-mcp/mcptest"
)

// createTables is the schema every test application starts with: users, and
// posts that belong to them.
var createTables = db.Migration{Name: "2026_12_03_000000_create_tables", Run: func(ctx context.Context) error {
	schema := db.From(ctx).Schema()
	if err := schema.Create(ctx, "users", func(table *db.Blueprint) {
		table.ID()
		table.String("email").Unique()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "posts", func(table *db.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained()
		table.String("title")
		table.Text("body").Nullable()
	})
}}

// newApp starts a test application with an in-memory SQLite database. Each
// change adjusts the options first, such as adding a named connection.
func newApp(t *testing.T, changes ...func(options *laravel.Options)) *laraveltest.Client {
	t.Helper()
	options := laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Config:     laraveltest.Config(),
		Migrations: []db.Migration{createTables},
	}
	options.Config.Database.URL = "sqlite::memory:"
	for _, change := range changes {
		change(&options)
	}

	return laraveltest.New(t, options, laraveltest.RefreshDatabase)
}

// connect starts a test application and connects an MCP client to Boost's
// server inside it.
func connect(t *testing.T, changes ...func(options *laravel.Options)) (*mcptest.Client, *laraveltest.Client) {
	t.Helper()
	app := newApp(t, changes...)

	return mcptest.Connect(t, app.Context(), boost.Server()), app
}
