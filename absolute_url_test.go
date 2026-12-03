package boost_test

import (
	"testing"

	laravel "go.laravel.com"
)

func withAppURL(options *laravel.Options) {
	options.Config.App.URL = "https://acme.test"
}

func TestGetAbsoluteURLForAPath(t *testing.T) {
	client, _ := connect(t, withAppURL)

	client.CallTool("get-absolute-url", map[string]any{"path": "/dashboard"}).
		AssertOk().
		AssertSee("https://acme.test/dashboard")
}

func TestGetAbsoluteURLForANamedRoute(t *testing.T) {
	client, _ := connect(t, withAppURL, withRoutes)

	client.CallTool("get-absolute-url", map[string]any{"route": "posts.show", "parameters": map[string]any{"post": "42"}}).
		AssertOk().
		AssertSee("https://acme.test/posts/42")
}

func TestGetAbsoluteURLExplainsARouteError(t *testing.T) {
	client, _ := connect(t, withAppURL, withRoutes)

	client.CallTool("get-absolute-url", map[string]any{"route": "posts.show"}).
		AssertError().
		AssertSee("post")
	client.CallTool("get-absolute-url", map[string]any{"route": "missing"}).
		AssertError().
		AssertSee("list-routes")
}

func TestGetAbsoluteURLNeedsAPathOrARoute(t *testing.T) {
	client, _ := connect(t, withAppURL)

	client.CallTool("get-absolute-url", map[string]any{}).AssertError()
	client.CallTool("get-absolute-url", map[string]any{"path": "/a", "route": "b"}).AssertError()
}
