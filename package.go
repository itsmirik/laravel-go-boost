package boost

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

// missingPackageMessage tells the agent, and through it the developer, how to
// enable tools that need Boost's package.
const missingPackageMessage = "This tool needs Boost's package: add boost.New() to laravel.Options.Packages in bootstrap/app.go."

// Package lets Boost's tools see parts of the application that a context
// doesn't carry, such as its routes. List it in laravel.Options.Packages
// next to the MCP package that serves [Server]:
//
//	Packages: []laravel.Package{
//		boost.New(),
//		mcp.New().Local("boost", boost.Server()),
//	}
type Package struct{}

// New returns Boost's package.
func New() *Package {
	return &Package{}
}

// installed is what the package records about the application it is
// installed in. Routers derived from one router share its route table, so the
// router the package receives lists every route, whichever group added it.
type installed struct {
	router *routing.Router
	// browserLogs reports whether pages send their console output to
	// browser-logs, which they do only in local development.
	browserLogs bool
}

// Register records the application's router for list-routes. In local
// development it also injects the browser logger into HTML pages and adds
// the route that receives what they report.
func (*Package) Register(app *laravel.Registrar) error {
	state := &installed{browserLogs: app.Config().App.Env == config.Local}
	app.Services(state)
	app.Bare(func(route *routing.Router, _ *config.Config) {
		state.router = route
		if state.browserLogs {
			route.Post(browserLogsPath, receiveBrowserLogs)
		}
	})
	if state.browserLogs {
		app.Middleware(func(m *laravel.Middleware) { m.Web.Append(browserLogger{}) })
	}
	app.Commands(&installCommand{basePath: app.Config().App.BasePath}, &updateCommand{basePath: app.Config().App.BasePath})

	return nil
}

// installedOn returns what the package recorded about ctx's application, or
// an error for the agent when the package isn't installed.
func installedOn(ctx context.Context) (state *installed, rejected *mcp.Response) {
	defer func() {
		if recover() != nil {
			state, rejected = nil, mcp.Error(missingPackageMessage)
		}
	}()
	state = laravel.ServicesOf[*installed](ctx)
	if state.router == nil {
		return nil, mcp.Error(missingPackageMessage)
	}

	return state, nil
}
