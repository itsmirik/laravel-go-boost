// Command app is a minimal Laravel for Go application with Boost installed,
// for trying Boost's tools with an agent:
//
//	DATABASE_URL=sqlite:boost-example.db LOG_CHANNEL=stderr,daily go run ./examples/app mcp:start boost
package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	mcp "github.com/itsmirik/laravel-go-mcp"

	boost "github.com/itsmirik/laravel-go-boost"
)

func home(*web.Request) *web.Response { return web.Text("Hello from the Boost example") }

func main() {
	laravel.Run(laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/", home).Name("home")
			},
		},
		Packages: []laravel.Package{
			boost.New(),
			mcp.New().Local("boost", boost.Server()),
		},
	})
}
