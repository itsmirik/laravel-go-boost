package boost

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// serverName is the name Boost's server is listed under in agents' MCP
// configuration, as laravel/boost lists it.
const serverName = "laravel-boost"

// errUneditable marks a configuration file Boost won't edit, such as JSON
// with comments, which rewriting would lose.
var errUneditable = errors.New("boost: the file isn't plain JSON")

// member is one key of a JSON object, with its value as written.
type member struct {
	key   string
	value json.RawMessage
}

// writeJSONServer lists entry as Boost's server under key in the JSON file at
// path, keeping the file's other keys and servers in their order.
func writeJSONServer(path, key string, entry any) error {
	data, err := readOptional(path)
	if err != nil {
		return err
	}
	root, err := objectMembers(data)
	if err != nil {
		return err
	}
	servers, err := objectMembers(valueOf(root, key))
	if err != nil {
		servers = nil // Not an object: Boost's servers replace it.
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	serversJSON, err := encodeObject(set(servers, serverName, encoded))
	if err != nil {
		return err
	}
	out, err := encodeObject(set(root, key, serversJSON))
	if err != nil {
		return err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, out, "", "    "); err != nil {
		return err
	}
	pretty.WriteByte('\n')

	return writeFile(path, pretty.Bytes())
}

// objectMembers returns the members of the JSON object data, in order. Empty
// data is an empty object.
func objectMembers(data []byte) ([]member, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	if !json.Valid(data) {
		return nil, errUneditable
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if open, err := decoder.Token(); err != nil || open != json.Delim('{') {
		return nil, errUneditable
	}
	var members []member
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		members = append(members, member{key: token.(string), value: value})
	}

	return members, nil
}

func valueOf(members []member, key string) json.RawMessage {
	for _, m := range members {
		if m.key == key {
			return m.value
		}
	}

	return nil
}

// set returns members with key set to value, in its place if key is there
// and last otherwise.
func set(members []member, key string, value json.RawMessage) []member {
	out := make([]member, 0, len(members)+1)
	replaced := false
	for _, m := range members {
		if m.key == key {
			m = member{key: key, value: value}
			replaced = true
		}
		out = append(out, m)
	}
	if !replaced {
		out = append(out, member{key: key, value: value})
	}

	return out
}

func encodeObject(members []member) (json.RawMessage, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range members {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(m.key)
		if err != nil {
			return nil, err
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(m.value)
	}
	b.WriteByte('}')

	return b.Bytes(), nil
}

// writeTOMLServer lists command as Boost's server in the table
// [table.laravel-boost] of the TOML file at path, replacing that table if it
// is there and keeping everything else.
func writeTOMLServer(path, table string, command []string) error {
	data, err := readOptional(path)
	if err != nil {
		return err
	}
	header := "[" + table + "." + serverName + "]"
	kept := strings.TrimRight(withoutTable(string(data), header), "\n")
	args := make([]string, 0, len(command)-1)
	for _, arg := range command[1:] {
		args = append(args, strconv.Quote(arg))
	}
	section := fmt.Sprintf("%s\ncommand = %s\nargs = [%s]\n", header, strconv.Quote(command[0]), strings.Join(args, ", "))
	if kept != "" {
		section = kept + "\n\n" + section
	}

	return writeFile(path, []byte(section))
}

// withoutTable returns the TOML document with the table that header opens
// removed, up to the next table.
func withoutTable(document, header string) string {
	var b strings.Builder
	skipping := false
	for line := range strings.SplitAfterSeq(document, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			skipping = trimmed == header
		}
		if !skipping {
			b.WriteString(line)
		}
	}

	return b.String()
}

// readOptional reads the file at path, or nothing if there is none.
func readOptional(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	return data, err
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
