// Command app is a minimal Laravel for Go application with Boost installed,
// for trying Boost's tools with an agent:
//
//	APP_ENV=local DATABASE_URL=sqlite:boost-example.db LOG_CHANNEL=stderr,daily go run ./examples/app mcp:start boost
//
// Serve it with the same variables and `serve`, open it in a browser, then
// call browser-logs.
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

// home is a page whose scripts fail, so browser-logs has something to show
// when APP_ENV=local.
func home(*web.Request) *web.Response {
	return web.HTML(`<!DOCTYPE html>
<html>
<head><title>Boost example</title></head>
<body>
<h1>Hello from the Boost example</h1>
<script>
console.warn("This warning reaches browser-logs");
console.error("This error reaches browser-logs");
setTimeout(() => { undefinedFunction(); });
</script>
</body>
</html>`)
}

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
