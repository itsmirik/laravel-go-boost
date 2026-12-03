package boost_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
)

func TestDatabaseQueryReturnsRows(t *testing.T) {
	client, app := connect(t)
	if _, err := db.Exec(app.Context(), "insert into users (email) values (?)", "taylor@example.com"); err != nil {
		t.Fatal(err)
	}

	client.CallTool("database-query", map[string]any{"query": "select id, email from users"}).
		AssertOk().
		AssertSee(`"email":"taylor@example.com"`).
		AssertSee(`"row_count":1`)
}

func TestDatabaseQueryRejectsWrites(t *testing.T) {
	client, _ := connect(t)

	for _, query := range []string{
		"delete from users",
		"  UPDATE users set email = 'x'",
		"insert into users (email) values ('x')",
		"drop table users",
		"select 1; delete from users",
	} {
		t.Run(query, func(t *testing.T) {
			client.CallTool("database-query", map[string]any{"query": query}).
				AssertError().
				AssertSee("only runs one read-only statement")
		})
	}
}

func TestDatabaseQueryRollsBackAWriteHiddenBehindWith(t *testing.T) {
	client, app := connect(t)
	if _, err := db.Exec(app.Context(), "insert into users (email) values (?)", "taylor@example.com"); err != nil {
		t.Fatal(err)
	}

	client.CallTool("database-query", map[string]any{"query": "with x as (select 1) delete from users"}).AssertOk()

	count, err := db.SelectOne[int](app.Context(), "select count(*) from users")
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("users = %d after the query, want 1: the write was not rolled back", count)
	}
}

func TestDatabaseQueryAllowsReadOnlyKeywords(t *testing.T) {
	client, _ := connect(t)

	for _, query := range []string{
		"select 1 as one;",
		"with x as (select 1 as one) select one from x",
		"explain query plan select * from users",
		"pragma table_info(users)",
	} {
		t.Run(query, func(t *testing.T) {
			client.CallTool("database-query", map[string]any{"query": query}).AssertOk()
		})
	}
}

func TestDatabaseQueryCapsRows(t *testing.T) {
	client, app := connect(t)
	for i := range 5 {
		if _, err := db.Exec(app.Context(), "insert into users (email) values (?)", fmt.Sprintf("user%d@example.com", i)); err != nil {
			t.Fatal(err)
		}
	}

	client.CallTool("database-query", map[string]any{"query": "select email from users order by id", "limit": 2}).
		AssertOk().
		AssertSee("user1@example.com").
		AssertDontSee("user2@example.com").
		AssertSee(`"truncated":true`)
}

func TestDatabaseQueryShowsTheDatabaseError(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("database-query", map[string]any{"query": "select * from comments"}).
		AssertError().
		AssertSee("comments")
}

func TestDatabaseQueryRequiresAQuery(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("database-query", map[string]any{}).AssertError()
}
