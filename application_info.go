package boost

import (
	"context"
	"runtime"
	"runtime/debug"

	"go.laravel.com/config"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

// frameworkModule is Laravel for Go's module path.
const frameworkModule = "go.laravel.com"

type applicationInfo struct {
	Name             string   `json:"name"`
	Environment      string   `json:"environment"`
	Debug            bool     `json:"debug"`
	URL              string   `json:"url"`
	Module           string   `json:"module,omitempty"`
	GoVersion        string   `json:"go_version"`
	FrameworkVersion string   `json:"framework_version,omitempty"`
	DatabaseDriver   string   `json:"database_driver,omitempty"`
	Modules          []module `json:"modules"`
}

type module struct {
	Path    string `json:"path"`
	Version string `json:"version"`
}

func applicationInfoTool() *mcp.Tool {
	return mcp.NewTool("application-info",
		"Describe the application: its name, environment, Go and Laravel for Go versions, database driver, and every Go module it is built with. Call it once at the start of a task, so the code you write matches the installed versions.",
		applicationInfoOf,
		mcp.Title("Application info"), mcp.ReadOnly(), mcp.Idempotent())
}

func applicationInfoOf(ctx context.Context, _ noInput) (*mcp.Response, error) {
	cfg := config.From(ctx)
	info := applicationInfo{
		Name:           cfg.App.Name,
		Environment:    string(cfg.App.Env),
		Debug:          cfg.App.Debug,
		URL:            cfg.App.URL,
		GoVersion:      runtime.Version(),
		DatabaseDriver: defaultDriver(cfg.Database),
		Modules:        []module{},
	}
	if build, ok := debug.ReadBuildInfo(); ok {
		info = withModules(info, build)
	}

	return mcp.JSON(info), nil
}

// withModules returns a copy of info with the modules build lists.
func withModules(info applicationInfo, build *debug.BuildInfo) applicationInfo {
	info.Module = build.Main.Path
	info.Modules = make([]module, 0, len(build.Deps))
	for _, dep := range build.Deps {
		if dep.Replace != nil {
			dep = dep.Replace
		}
		info.Modules = append(info.Modules, module{Path: dep.Path, Version: dep.Version})
		if dep.Path == frameworkModule {
			info.FrameworkVersion = dep.Version
		}
	}

	return info
}

// defaultDriver names the driver of the default connection: the named one
// DB_CONNECTION picks, or else the one DATABASE_URL configures.
func defaultDriver(database config.Database) string {
	connection := database.Connection
	if named, ok := database.Connections[database.Default]; ok {
		connection = named
	}

	return describeConnection(defaultConnection, connection, true).Driver
}
