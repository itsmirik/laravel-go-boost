package boost

import (
	"os"
	"os/exec"
	"path/filepath"
)

// mcpFormat is how an agent's configuration file lists MCP servers.
type mcpFormat int

const (
	// jsonServers lists {"command": ..., "args": [...]} under a JSON key.
	jsonServers mcpFormat = iota
	// openCodeServers lists {"type": "local", "command": [...]} under "mcp".
	openCodeServers
	// tomlServers lists [key.name] tables with command and args.
	tomlServers
)

// agent is an AI coding agent boost:install can configure, with the paths
// and detection laravel/boost uses for it.
type agent struct {
	id     string // Recorded in boost.json, as laravel/boost names it.
	label  string
	config string // The MCP configuration file, relative to the base path.
	key    string // The key or table that lists MCP servers in config.
	format mcpFormat
	// markers are files or directories whose presence in the project shows
	// the agent is used there.
	markers []string
	// commands are executables whose presence on PATH shows the agent is
	// installed on the machine.
	commands []string
}

// agents are the agents boost:install offers, in the order it lists them.
var agents = []agent{
	{id: "amp", label: "Amp", config: ".amp/settings.json", key: "amp.mcpServers", markers: []string{".amp"}, commands: []string{"amp"}},
	{id: "antigravity", label: "Antigravity", config: ".agents/mcp_config.json", key: "mcpServers", markers: []string{".gemini", ".agents/mcp_config.json"}, commands: []string{"antigravity"}},
	{id: "claude_code", label: "Claude Code", config: ".mcp.json", key: "mcpServers", markers: []string{".claude", "CLAUDE.md"}, commands: []string{"claude"}},
	{id: "codex", label: "Codex", config: ".codex/config.toml", key: "mcp_servers", format: tomlServers, markers: []string{".codex"}, commands: []string{"codex"}},
	{id: "copilot", label: "GitHub Copilot", config: ".vscode/mcp.json", key: "servers", markers: []string{".vscode", ".github/copilot-instructions.md"}, commands: []string{"code"}},
	{id: "cursor", label: "Cursor", config: ".cursor/mcp.json", key: "mcpServers", markers: []string{".cursor"}, commands: []string{"cursor"}},
	{id: "grok_build", label: "Grok Build", config: ".grok/config.toml", key: "mcp_servers", format: tomlServers, markers: []string{".grok"}, commands: []string{"grok"}},
	{id: "junie", label: "Junie", config: ".junie/mcp/mcp.json", key: "mcpServers", markers: []string{".idea", ".junie"}},
	{id: "kiro", label: "Kiro", config: ".kiro/settings/mcp.json", key: "mcpServers", markers: []string{".kiro"}, commands: []string{"kiro"}},
	{id: "opencode", label: "OpenCode", config: "opencode.json", key: "mcp", format: openCodeServers, markers: []string{"opencode.json", "opencode.jsonc"}, commands: []string{"opencode"}},
	{id: "pi", label: "Pi", config: ".pi/mcp.json", key: "mcpServers", markers: []string{".pi"}, commands: []string{"pi"}},
	{id: "zed", label: "Zed", config: ".zed/settings.json", key: "context_servers", markers: []string{".zed"}, commands: []string{"zed"}},
}

// detected reports whether the project at base uses the agent, or the
// machine has it installed.
func (a agent) detected(base string) bool {
	for _, marker := range a.markers {
		if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(marker))); err == nil {
			return true
		}
	}
	for _, command := range a.commands {
		if _, err := exec.LookPath(command); err == nil {
			return true
		}
	}

	return false
}

// configPath is where the agent's MCP configuration lives for the project at
// base. OpenCode reads opencode.jsonc instead when the project has one.
func (a agent) configPath(base string) string {
	if a.format == openCodeServers {
		if _, err := os.Stat(filepath.Join(base, "opencode.jsonc")); err == nil {
			return filepath.Join(base, "opencode.jsonc")
		}
	}

	return filepath.Join(base, filepath.FromSlash(a.config))
}

// serverEntry is the agent's configuration entry that starts command.
func (a agent) serverEntry(command []string) any {
	if a.format == openCodeServers {
		return map[string]any{"type": "local", "enabled": true, "command": command}
	}

	return map[string]any{"command": command[0], "args": command[1:]}
}
