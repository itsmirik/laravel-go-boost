package boost

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

const (
	defaultQueryLimit = 100
	maxQueryLimit     = 1000
)

// readOnlyKeywords are the statements database-query accepts. The keyword
// check only gives agents a clear message: every query also runs in a
// transaction that is always rolled back, which is what keeps writes, such as
// a data-modifying CTE or EXPLAIN ANALYZE of a DELETE, from persisting.
var readOnlyKeywords = []string{"select", "with", "explain", "show", "describe", "desc", "pragma", "values"}

const rejectedQueryMessage = "database-query only runs one read-only statement: SELECT, WITH, EXPLAIN, SHOW, DESCRIBE, PRAGMA, or VALUES."

type databaseQueryInput struct {
	Connection string `json:"connection,omitempty" jsonschema:"The database connection to use, from database-connections. Defaults to the default connection."`
	Query      string `json:"query" jsonschema:"One read-only SQL statement, such as SELECT. Use ? placeholders on MySQL and SQLite, $1 on PostgreSQL."`
	Limit      int    `json:"limit,omitempty" jsonschema:"The most rows to return, 1 to 1000. Defaults to 100."`
}

func (in *databaseQueryInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.Query, rule.Required),
		rule.Field(&in.Limit, rule.Min(0), rule.Max(maxQueryLimit)),
	)
}

type queryResult struct {
	Columns   []string         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	RowCount  int              `json:"row_count"`
	Truncated bool             `json:"truncated"`
}

// errRollback ends the query's transaction without committing it.
var errRollback = errors.New("boost: roll back")

func databaseQueryTool() *mcp.Tool {
	return mcp.NewTool("database-query",
		"Run one read-only SQL statement against the application's database and return the rows as JSON. The statement runs in a transaction that is always rolled back.",
		databaseQuery,
		mcp.Title("Database query"), mcp.ReadOnly())
}

func databaseQuery(ctx context.Context, in databaseQueryInput) (*mcp.Response, error) {
	ctx, rejected := onConnection(ctx, in.Connection)
	if rejected != nil {
		return rejected, nil
	}
	statement, ok := readOnlyStatement(in.Query)
	if !ok {
		return mcp.Error(rejectedQueryMessage), nil
	}
	limit := in.Limit
	if limit == 0 {
		limit = defaultQueryLimit
	}

	var result queryResult
	var queryErr error
	err := db.Transaction(ctx, func(ctx context.Context) error {
		result, queryErr = runQuery(ctx, statement, limit)

		return errRollback
	})
	if queryErr != nil {
		return mcp.Error("The query failed: " + queryErr.Error()), nil
	}
	if err != nil && !errors.Is(err, errRollback) {
		return nil, fmt.Errorf("rolling back the query: %w", err)
	}

	return mcp.JSON(result), nil
}

func runQuery(ctx context.Context, statement string, limit int) (queryResult, error) {
	rows, err := db.From(ctx).QueryContext(ctx, statement)
	if err != nil {
		return queryResult{}, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return queryResult{}, err
	}
	result := queryResult{Columns: columns, Rows: []map[string]any{}}
	for rows.Next() {
		if len(result.Rows) == limit {
			result.Truncated = true

			break
		}
		row, err := scanRow(rows, columns)
		if err != nil {
			return queryResult{}, err
		}
		result.Rows = append(result.Rows, row)
	}
	result.RowCount = len(result.Rows)

	return result, rows.Err()
}

func scanRow(rows *sql.Rows, columns []string) (map[string]any, error) {
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	if err := rows.Scan(pointers...); err != nil {
		return nil, err
	}
	row := make(map[string]any, len(columns))
	for i, name := range columns {
		row[name] = readable(values[i])
	}

	return row, nil
}

// readable turns raw bytes, which drivers return for text and decimals, into
// a string so agents see the value rather than base64.
func readable(value any) any {
	if b, ok := value.([]byte); ok {
		return string(b)
	}

	return value
}

// readOnlyStatement returns query without a trailing semicolon, and whether it
// is a single statement that starts with a read-only keyword.
func readOnlyStatement(query string) (string, bool) {
	statement := strings.TrimRight(strings.TrimSpace(query), "; \t\r\n")
	if statement == "" || hasSemicolonOutsideQuotes(statement) {
		return "", false
	}
	keyword := firstWord(strings.ToLower(statement))
	if !slices.Contains(readOnlyKeywords, keyword) {
		return "", false
	}
	// "PRAGMA journal_mode = delete" changes the database.
	if keyword == "pragma" && strings.Contains(statement, "=") {
		return "", false
	}

	return statement, true
}

// firstWord returns the letters statement starts with, so "select(" and
// "select\n" both give "select".
func firstWord(statement string) string {
	end := strings.IndexFunc(statement, func(r rune) bool { return r < 'a' || r > 'z' })
	if end == -1 {
		return statement
	}

	return statement[:end]
}

// hasSemicolonOutsideQuotes reports whether statement holds a ; that isn't
// inside a quoted string or identifier, meaning it holds a second statement.
func hasSemicolonOutsideQuotes(statement string) bool {
	var quote rune
	for _, r := range statement {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
		case r == '\'' || r == '"' || r == '`':
			quote = r
		case r == ';':
			return true
		}
	}

	return false
}
