package boost_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	boost "github.com/itsmirik/laravel-go-boost"
)

func showPost(*web.Request) *web.Response { return web.Text("post") }

func listPosts(*web.Request) *web.Response { return web.Text("posts") }

// withRoutes installs Boost's package and an app with web and API routes.
func withRoutes(options *laravel.Options) {
	options.Packages = append(options.Packages, boost.New())
	options.Routes = laravel.Routes{
		Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/posts/{post}", showPost).Name("posts.show")
		},
		API: func(route *routing.Router, _ *config.Config) {
			route.Get("/posts", listPosts).Name("api.posts.index")
			route.Post("/posts", listPosts).Name("api.posts.store")
		},
	}
}

func TestListRoutesListsEveryRoute(t *testing.T) {
	client, _ := connect(t, withRoutes)

	client.CallTool("list-routes", nil).
		AssertOk().
		AssertSee(`"uri":"/posts/{post}"`).
		AssertSee(`"name":"posts.show"`).
		AssertSee(`"name":"api.posts.index"`).
		AssertSee("boost_test.showPost")
}

func TestListRoutesFiltersByMethodNameAndPath(t *testing.T) {
	client, _ := connect(t, withRoutes)

	client.CallTool("list-routes", map[string]any{"method": "post"}).
		AssertOk().
		AssertSee("api.posts.store").
		AssertDontSee("api.posts.index")
	client.CallTool("list-routes", map[string]any{"name": "api."}).
		AssertOk().
		AssertSee("api.posts.index").
		AssertDontSee(`"posts.show"`)
	client.CallTool("list-routes", map[string]any{"path": "{post}"}).
		AssertOk().
		AssertSee("posts.show").
		AssertDontSee("api.posts.index")
}

func TestListRoutesAsksForThePackageWhenItIsMissing(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("list-routes", nil).
		AssertError().
		AssertSee("boost.New()")
}
