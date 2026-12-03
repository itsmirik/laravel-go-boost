package boost

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

// hiddenValue replaces a secret's value.
const hiddenValue = "(hidden)"

// secretSegment matches a key segment whose values are secrets, such as
// app.key, slack.bot_token, mail.mailers.ses.secret_access_key, or
// tracing.headers, whose values carry authorization headers.
var secretSegment = regexp.MustCompile(`(^|_)(keys?|secret|token|password|credentials?|headers|dsn)($|_)`)

// configEntry is one setting: its dot key and its value, hidden if secret.
type configEntry struct {
	key   string
	value any
}

type getConfigInput struct {
	Key string `json:"key" jsonschema:"A config key from list-config-keys, such as app.name, or a key's start, such as database, to read every value under it."`
}

func (in *getConfigInput) Rules() validation.Rules {
	return validation.For(in, rule.Field(&in.Key, rule.Required))
}

type listConfigKeysInput struct {
	Prefix string `json:"prefix,omitempty" jsonschema:"Only keys that start with this text, such as database."`
}

func getConfigTool() *mcp.Tool {
	return mcp.NewTool("get-config",
		"Read the application's configuration by dot key, such as app.url or database. Secrets, such as keys, tokens, and passwords, are hidden.",
		getConfig,
		mcp.Title("Get config"), mcp.ReadOnly(), mcp.Idempotent())
}

func listConfigKeysTool() *mcp.Tool {
	return mcp.NewTool("list-config-keys",
		"List the application's configuration keys in dot notation, without their values. Read a value with get-config.",
		listConfigKeys,
		mcp.Title("List config keys"), mcp.ReadOnly(), mcp.Idempotent())
}

func getConfig(ctx context.Context, in getConfigInput) (*mcp.Response, error) {
	values := map[string]any{}
	for _, entry := range configEntries(config.From(ctx)) {
		if entry.key == in.Key || strings.HasPrefix(entry.key, in.Key+".") {
			values[entry.key] = entry.value
		}
	}
	if len(values) == 0 {
		return mcp.Error(fmt.Sprintf("No config key is %q or starts with it. Call list-config-keys to see the keys.", in.Key)), nil
	}

	return mcp.JSON(values), nil
}

func listConfigKeys(ctx context.Context, in listConfigKeysInput) (*mcp.Response, error) {
	keys := []string{}
	for _, entry := range configEntries(config.From(ctx)) {
		if strings.HasPrefix(entry.key, in.Prefix) {
			keys = append(keys, entry.key)
		}
	}

	return mcp.JSON(map[string]any{"keys": keys}), nil
}

// configEntries flattens cfg into dot keys in declaration order. Struct
// fields become snake_case segments, map keys and slice indexes become
// segments too, and an embedded struct's fields belong to the struct that
// embeds it, so database.url is the default connection's URL.
func configEntries(cfg *config.Config) []configEntry {
	var entries []configEntry
	var walk func(key string, v reflect.Value, secret bool)
	walk = func(key string, v reflect.Value, secret bool) {
		if leaf, ok := leafValue(v); ok {
			entries = append(entries, configEntry{key: key, value: shown(leaf, secret)})

			return
		}
		switch v.Kind() {
		case reflect.Pointer, reflect.Interface:
			walk(key, v.Elem(), secret)
		case reflect.Struct:
			for i := range v.NumField() {
				field := v.Type().Field(i)
				if !field.IsExported() {
					continue
				}
				if field.Anonymous {
					walk(key, v.Field(i), secret)

					continue
				}
				segment := db.ColumnName(field.Name)
				walk(joinKey(key, segment), v.Field(i), secret || secretSegment.MatchString(segment))
			}
		case reflect.Map:
			for _, k := range sortedMapKeys(v) {
				segment := strings.ToLower(fmt.Sprint(k.Interface()))
				walk(joinKey(key, segment), v.MapIndex(k), secret || secretSegment.MatchString(segment))
			}
		case reflect.Slice, reflect.Array:
			for i := range v.Len() {
				walk(joinKey(key, fmt.Sprint(i)), v.Index(i), secret)
			}
		}
	}
	walk("", reflect.ValueOf(cfg).Elem(), false)

	return entries
}

// leafValue returns v as a value to show when it is one: a scalar, a value
// that names itself with String (such as a time.Duration), a list of
// scalars, or nothing (a nil pointer, map, or slice). Functions and
// channels have no value to show.
func leafValue(v reflect.Value) (any, bool) {
	if !v.IsValid() {
		return nil, true
	}
	if stringer, ok := v.Interface().(fmt.Stringer); ok && v.Kind() != reflect.Struct && v.Kind() != reflect.Pointer {
		return stringer.String(), true
	}
	switch v.Kind() {
	case reflect.String:
		return safeString(v.String()), true
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return v.Interface(), true
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		if v.IsNil() {
			return nil, true
		}
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return nil, true
	}
	if (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) && isScalar(v.Type().Elem()) {
		list := make([]any, 0, v.Len())
		for i := range v.Len() {
			item, _ := leafValue(v.Index(i))
			list = append(list, item)
		}

		return list, true
	}

	return nil, false
}

func isScalar(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array, reflect.Pointer, reflect.Interface:
		return false
	}

	return true
}

// shown returns value, or hiddenValue in its place when it is a secret that
// is set. An unset secret shows as empty, so agents can tell it is missing.
func shown(value any, secret bool) any {
	if !secret || value == nil || reflect.ValueOf(value).IsZero() {
		return value
	}

	return hiddenValue
}

// safeString hides the password and query string of a value that is a URL,
// such as a database or Redis URL, and returns any other text unchanged.
func safeString(s string) string {
	if !strings.Contains(s, ":") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" {
		return s
	}

	return safeURL(s)
}

func sortedMapKeys(v reflect.Value) []reflect.Value {
	keys := v.MapKeys()
	slices.SortFunc(keys, func(a, b reflect.Value) int {
		return strings.Compare(fmt.Sprint(a.Interface()), fmt.Sprint(b.Interface()))
	})

	return keys
}

func joinKey(prefix, segment string) string {
	if prefix == "" {
		return segment
	}

	return prefix + "." + segment
}
