package boost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/console"
)

// errNotInstalled is the answer when boost.json is missing or names no agents.
var errNotInstalled = errors.New("set up Boost with `go run . boost:install` first")

// updateCommand rewrites Boost's guidelines with this version's text for the
// agents boost.json records, as laravel/boost's boost:update does. It leaves
// MCP configuration alone.
type updateCommand struct {
	basePath string
}

func (*updateCommand) Name() string { return "boost:update" }
func (*updateCommand) Description() string {
	return "Update Laravel Boost's guidelines to this version's guidance"
}

func (cmd *updateCommand) Run(_ context.Context, c *console.Console) error {
	installed, err := readBoostConfig(cmd.basePath)
	if err != nil {
		return err
	}
	if !installed.Guidelines {
		c.Info("Boost's guidelines aren't installed, so there is nothing to update.")

		return nil
	}
	chosen := slices.DeleteFunc(slices.Clone(agents), func(a agent) bool { return !slices.Contains(installed.Agents, a.id) })
	if len(chosen) == 0 {
		return errNotInstalled
	}
	install := &installCommand{basePath: cmd.basePath, handle: installed.Handle}
	if err := install.installGuidelines(c, chosen, strings.Join(consoleCommand, " ")); err != nil {
		return err
	}
	c.Success("Boost's guidelines are up to date.")

	return nil
}

// readBoostConfig reads what boost:install recorded in boost.json.
func readBoostConfig(basePath string) (boostConfig, error) {
	var installed boostConfig
	data, err := os.ReadFile(filepath.Join(basePath, "boost.json"))
	if errors.Is(err, os.ErrNotExist) {
		return installed, errNotInstalled
	}
	if err != nil {
		return installed, err
	}
	if err := json.Unmarshal(data, &installed); err != nil {
		return installed, fmt.Errorf("boost.json isn't valid JSON (%w); run `go run . boost:install` again", err)
	}

	return installed, nil
}
