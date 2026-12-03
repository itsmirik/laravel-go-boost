package boost

import (
	"context"

	"go.laravel.com/urls"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

type absoluteURLInput struct {
	Path       string            `json:"path,omitempty" jsonschema:"A path in the application, such as /dashboard."`
	Route      string            `json:"route,omitempty" jsonschema:"A route name from list-routes, such as posts.show."`
	Parameters map[string]string `json:"parameters,omitempty" jsonschema:"The route's parameters by name, such as {\"post\": \"42\"}."`
}

func absoluteURLTool() *mcp.Tool {
	return mcp.NewTool("get-absolute-url",
		"Get the absolute URL for a path or a named route, using the application's URL. Use it before opening a page in a browser or sharing a link.",
		absoluteURL,
		mcp.Title("Get absolute URL"), mcp.ReadOnly(), mcp.Idempotent())
}

func absoluteURL(ctx context.Context, in absoluteURLInput) (*mcp.Response, error) {
	switch {
	case (in.Path == "") == (in.Route == ""):
		return mcp.Error("Pass either a path or a route name, not both."), nil
	case in.Path != "":
		return mcp.Text(urls.To(ctx, in.Path)), nil
	case !urls.Has(ctx, in.Route):
		return mcp.Error("No route is named " + in.Route + ". Call list-routes to see the route names."), nil
	}

	params := make(urls.Params, len(in.Parameters))
	for name, value := range in.Parameters {
		params[name] = value
	}
	link, err := urls.Route(ctx, in.Route, params)
	if err != nil {
		return mcp.Error("The URL can't be built: " + err.Error()), nil
	}

	return mcp.Text(link), nil
}
