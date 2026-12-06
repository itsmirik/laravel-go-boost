package boost

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/console"
)

const (
	featureGuidelines = "guidelines"
	featureMCP        = "mcp"
)

// installCommand configures AI agents to use Boost in the project, as
// laravel/boost's boost:install does: it lists Boost's MCP server in each
// agent's configuration and adds Boost's guidelines to AGENTS.md. New
// Laravel for Go applications already ship AGENTS.md, CLAUDE.md and agent
// skills, so Boost adds only what they lack.
type installCommand struct {
	basePath   string
	mcp        bool
	guidelines bool
	handle     string
}

func (*installCommand) Name() string { return "boost:install" }
func (*installCommand) Description() string {
	return "Configure AI agents to use Laravel Boost in this project"
}

func (cmd *installCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.mcp, "mcp", false, "Install the MCP server configuration")
	flags.BoolVar(&cmd.guidelines, "guidelines", false, "Install the AI guidelines")
	flags.StringVar(&cmd.handle, "handle", "boost", "The handle Boost's server is installed under with mcp.New().Local")
}

// boostConfig is what boost.json records about an installation.
type boostConfig struct {
	Agents     []string `json:"agents"`
	Guidelines bool     `json:"guidelines"`
	MCP        bool     `json:"mcp"`
	Handle     string   `json:"handle"`
}

func (cmd *installCommand) Run(ctx context.Context, c *console.Console) error {
	features, err := cmd.features(ctx, c)
	if err != nil {
		return err
	}
	chosen, err := cmd.agents(ctx, c)
	if err != nil {
		return err
	}
	run := consoleCommand
	var failed []string
	if slices.Contains(features, featureMCP) {
		failed = cmd.installMCP(c, chosen, append(slices.Clone(run), "mcp:start", cmd.handle))
	}
	if slices.Contains(features, featureGuidelines) {
		if err := cmd.installGuidelines(c, chosen, strings.Join(run, " ")); err != nil {
			return err
		}
	}
	if err := cmd.record(chosen, features); err != nil {
		return err
	}
	if len(failed) > 0 {
		return fmt.Errorf("add Boost's server to %s by hand, as shown above", strings.Join(failed, ", "))
	}
	c.Success("Boost is installed. Restart your agents so they load it.")

	return nil
}

// features returns the features the flags name, or asks for them.
func (cmd *installCommand) features(ctx context.Context, c *console.Console) ([]string, error) {
	if cmd.mcp || cmd.guidelines {
		var features []string
		if cmd.guidelines {
			features = append(features, featureGuidelines)
		}
		if cmd.mcp {
			features = append(features, featureMCP)
		}

		return features, nil
	}

	return c.MultiSelect(ctx, "Which Boost features would you like to configure?", []console.Item[string]{
		{Value: featureGuidelines, Label: "AI guidelines", Hint: "Adds how to use Boost's tools to AGENTS.md"},
		{Value: featureMCP, Label: "MCP server configuration", Hint: "Lists Boost's server in each agent's MCP configuration"},
	}, console.Defaults(featureGuidelines, featureMCP), console.Required())
}

// agents asks which agents to configure, starting from those the project
// uses or the machine has.
func (cmd *installCommand) agents(ctx context.Context, c *console.Console) ([]agent, error) {
	items := make([]console.Item[string], 0, len(agents))
	var detected []any
	for _, a := range agents {
		items = append(items, console.Item[string]{Value: a.id, Label: a.label})
		if a.detected(cmd.basePath) {
			detected = append(detected, a.id)
		}
	}
	ids, err := c.MultiSelect(ctx, "Which AI agents would you like to configure?", items, console.Defaults(detected...))
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, errors.New("select at least one agent to configure")
	}

	return slices.DeleteFunc(slices.Clone(agents), func(a agent) bool { return !slices.Contains(ids, a.id) }), nil
}

// installMCP lists Boost's server in each agent's configuration. It returns
// the files it couldn't edit, after showing what to add to them.
func (cmd *installCommand) installMCP(c *console.Console, chosen []agent, command []string) []string {
	var failed []string
	for _, a := range chosen {
		path := a.configPath(cmd.basePath)
		display := cmd.display(path)
		var err error
		if a.format == tomlServers {
			err = writeTOMLServer(path, a.key, command)
		} else {
			err = writeJSONServer(path, a.key, a.serverEntry(command))
		}
		if err != nil {
			c.Warn(fmt.Sprintf("%s: couldn't edit `%s` (%v). Add this under %q:\n%s", a.label, display, err, a.key, snippet(a, command)))
			failed = append(failed, display)

			continue
		}
		c.Step(fmt.Sprintf("%s: Boost's MCP server is listed in `%s`.", a.label, display))
	}

	return failed
}

// snippet is the entry to add to an agent's configuration by hand.
func snippet(a agent, command []string) string {
	if a.format == tomlServers {
		quoted := make([]string, 0, len(command)-1)
		for _, arg := range command[1:] {
			quoted = append(quoted, fmt.Sprintf("%q", arg))
		}

		return fmt.Sprintf("[%s.%s]\ncommand = %q\nargs = [%s]", a.key, serverName, command[0], strings.Join(quoted, ", "))
	}
	entry, _ := json.MarshalIndent(map[string]any{serverName: a.serverEntry(command)}, "", "    ")

	return string(entry)
}

func (cmd *installCommand) installGuidelines(c *console.Console, chosen []agent, run string) error {
	block := guidelinesBlock(run)
	for _, path := range guidelinesFiles(cmd.basePath, chosen) {
		if err := writeGuidelines(path, block); err != nil {
			return fmt.Errorf("writing Boost's guidelines to %s: %w", cmd.display(path), err)
		}
		c.Step(fmt.Sprintf("Boost's guidelines are in `%s`.", cmd.display(path)))
	}

	return nil
}

// record writes the choices to boost.json, so they can be applied again.
func (cmd *installCommand) record(chosen []agent, features []string) error {
	ids := make([]string, 0, len(chosen))
	for _, a := range chosen {
		ids = append(ids, a.id)
	}
	data, err := json.MarshalIndent(boostConfig{
		Agents:     ids,
		Guidelines: slices.Contains(features, featureGuidelines),
		MCP:        slices.Contains(features, featureMCP),
		Handle:     cmd.handle,
	}, "", "    ")
	if err != nil {
		return err
	}

	return writeFile(filepath.Join(cmd.basePath, "boost.json"), append(data, '\n'))
}

func (cmd *installCommand) display(path string) string {
	if rel, err := filepath.Rel(cmd.basePath, path); err == nil {
		return filepath.ToSlash(rel)
	}

	return path
}

// consoleCommand is how agents run the application's console commands. It
// is always Go: a laravel command on PATH may be PHP's Laravel installer,
// which can't run a Go application's commands.
var consoleCommand = []string{"go", "run", "."}
