package boost_test

import "testing"

func TestDatabaseSchemaListsEveryTableWithItsColumns(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("database-schema", nil).
		AssertOk().
		AssertSee(`"name":"posts"`).
		AssertSee(`"name":"users"`).
		AssertSee(`"name":"title"`).
		AssertSee(`"name":"email"`)
}

func TestDatabaseSchemaFiltersByTableAndShowsIndexesAndForeignKeys(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("database-schema", map[string]any{"table": "posts"}).
		AssertOk().
		AssertSee(`"name":"posts"`).
		AssertSee(`"foreign_table":"users"`).
		AssertSee(`"primary":true`).
		AssertDontSee(`"name":"email"`)
}

func TestDatabaseSchemaSaysWhenATableDoesNotExist(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("database-schema", map[string]any{"table": "comments"}).
		AssertError().
		AssertSee(`No table named "comments"`)
}

func TestDatabaseSchemaIsReadOnly(t *testing.T) {
	client, _ := connect(t)

	tool := client.Tool("database-schema")

	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
		t.Fatalf("annotations = %+v, want read-only", tool.Annotations)
	}
}
