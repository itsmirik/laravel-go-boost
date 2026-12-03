package boost

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

type databaseSchemaInput struct {
	Connection string `json:"connection,omitempty" jsonschema:"The database connection to use, from database-connections. Defaults to the default connection."`
	Table      string `json:"table,omitempty" jsonschema:"Only describe this table, with its indexes and foreign keys. Omit it to list every table and its columns."`
}

type tableSchema struct {
	Name        string       `json:"name"`
	Columns     []column     `json:"columns"`
	Indexes     []index      `json:"indexes,omitempty"`
	ForeignKeys []foreignKey `json:"foreign_keys,omitempty"`
}

type column struct {
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	Nullable      bool    `json:"nullable"`
	Default       *string `json:"default,omitempty"`
	AutoIncrement bool    `json:"auto_increment,omitempty"`
	Comment       string  `json:"comment,omitempty"`
}

type index struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique"`
	Primary bool     `json:"primary"`
}

type foreignKey struct {
	Name           string   `json:"name,omitempty"`
	Columns        []string `json:"columns"`
	ForeignTable   string   `json:"foreign_table"`
	ForeignColumns []string `json:"foreign_columns"`
	OnUpdate       string   `json:"on_update"`
	OnDelete       string   `json:"on_delete"`
}

func databaseSchemaTool() *mcp.Tool {
	return mcp.NewTool("database-schema",
		"Read the application's database schema: every table with its columns, or one table with its columns, indexes, and foreign keys. Use it before writing a query, model, or migration.",
		databaseSchema,
		mcp.Title("Database schema"), mcp.ReadOnly(), mcp.Idempotent())
}

func databaseSchema(ctx context.Context, in databaseSchemaInput) (*mcp.Response, error) {
	ctx, rejected := onConnection(ctx, in.Connection)
	if rejected != nil {
		return rejected, nil
	}
	tables, err := schema.Tables(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing tables: %w", err)
	}
	if in.Table == "" {
		return describeTables(ctx, tables)
	}
	if !slices.ContainsFunc(tables, func(t db.TableInfo) bool { return t.Name == in.Table }) {
		return mcp.Error(fmt.Sprintf("No table named %q. Call database-schema without a table to list them.", in.Table)), nil
	}
	table, err := describeTable(ctx, in.Table)
	if err != nil {
		return nil, err
	}

	return mcp.JSON(table), nil
}

func describeTables(ctx context.Context, tables []db.TableInfo) (*mcp.Response, error) {
	described := make([]tableSchema, 0, len(tables))
	for _, t := range tables {
		columns, err := columnsOf(ctx, t.Name)
		if err != nil {
			return nil, err
		}
		described = append(described, tableSchema{Name: t.Name, Columns: columns})
	}

	return mcp.JSON(map[string]any{"tables": described}), nil
}

func describeTable(ctx context.Context, name string) (tableSchema, error) {
	columns, err := columnsOf(ctx, name)
	if err != nil {
		return tableSchema{}, err
	}
	indexes, err := schema.Indexes(ctx, name)
	if err != nil {
		return tableSchema{}, fmt.Errorf("listing indexes of %s: %w", name, err)
	}
	keys, err := schema.ForeignKeys(ctx, name)
	if err != nil {
		return tableSchema{}, fmt.Errorf("listing foreign keys of %s: %w", name, err)
	}

	return tableSchema{Name: name, Columns: columns, Indexes: mapSlice(indexes, toIndex), ForeignKeys: mapSlice(keys, toForeignKey)}, nil
}

func columnsOf(ctx context.Context, table string) ([]column, error) {
	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return nil, fmt.Errorf("listing columns of %s: %w", table, err)
	}

	return mapSlice(columns, toColumn), nil
}

func toColumn(c db.ColumnInfo) column {
	return column{Name: c.Name, Type: c.Type, Nullable: c.Nullable, Default: c.Default, AutoIncrement: c.AutoIncrement, Comment: c.Comment}
}

func toIndex(i db.IndexInfo) index {
	return index{Name: i.Name, Columns: i.Columns, Unique: i.Unique, Primary: i.Primary}
}

func toForeignKey(k db.ForeignKeyInfo) foreignKey {
	return foreignKey{Name: k.Name, Columns: k.Columns, ForeignTable: k.ForeignTable, ForeignColumns: k.ForeignColumns, OnUpdate: k.OnUpdate, OnDelete: k.OnDelete}
}

// mapSlice returns a new slice holding convert applied to each element of in.
func mapSlice[T, U any](in []T, convert func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, convert(v))
	}

	return out
}
