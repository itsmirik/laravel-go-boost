package boost_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db/postgres"
)

func withReporting(url string) func(options *laravel.Options) {
	return func(options *laravel.Options) {
		options.Config.Database.Connections = map[string]config.Connection{"reporting": {URL: url}}
	}
}

func TestDatabaseConnectionsListsTheDefaultAndNamedConnections(t *testing.T) {
	client, _ := connect(t, withReporting("sqlite::memory:"))

	client.CallTool("database-connections", nil).
		AssertOk().
		AssertSee(`"name":"default"`).
		AssertSee(`"name":"reporting"`).
		AssertSee(`"driver":"sqlite"`).
		AssertSee(`"default":true`)
}

func TestDatabaseConnectionsNeverShowsPasswordsOrQueryStrings(t *testing.T) {
	withPostgres := func(options *laravel.Options) { options.Drivers = append(options.Drivers, postgres.Driver) }
	client, _ := connect(t, withPostgres, withReporting("postgres://app:s3cret@db.internal:5432/reports?sslpassword=hunter2"))

	client.CallTool("database-connections", nil).
		AssertOk().
		AssertSee(`"driver":"postgres"`).
		AssertSee("db.internal:5432/reports").
		AssertDontSee("s3cret").
		AssertDontSee("hunter2")
}

func TestDatabaseSchemaReadsANamedConnection(t *testing.T) {
	client, _ := connect(t, withReporting("sqlite::memory:"))

	client.CallTool("database-schema", map[string]any{"connection": "reporting"}).
		AssertOk().
		AssertDontSee(`"name":"users"`)
}

func TestDatabaseQueryRunsOnANamedConnection(t *testing.T) {
	client, _ := connect(t, withReporting("sqlite::memory:"))

	client.CallTool("database-query", map[string]any{"connection": "reporting", "query": "select * from users"}).
		AssertError().
		AssertSee("no such table")
}

func TestDatabaseToolsRejectAnUnknownConnection(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("database-schema", map[string]any{"connection": "analytics"}).
		AssertError().
		AssertSee(`No database connection named "analytics"`)
	client.CallTool("database-query", map[string]any{"connection": "analytics", "query": "select 1"}).
		AssertError().
		AssertSee(`No database connection named "analytics"`)
}
