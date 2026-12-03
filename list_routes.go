package boost

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/web"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

type listRoutesInput struct {
	Method string `json:"method,omitempty" jsonschema:"Only routes that answer this HTTP method, such as GET."`
	Path   string `json:"path,omitempty" jsonschema:"Only routes whose URI contains this text."`
	Name   string `json:"name,omitempty" jsonschema:"Only routes whose name contains this text."`
}

type routeInfo struct {
	Methods    []string `json:"methods"`
	URI        string   `json:"uri"`
	Name       string   `json:"name,omitempty"`
	Domain     string   `json:"domain,omitempty"`
	Handler    string   `json:"handler"`
	Middleware []string `json:"middleware,omitempty"`
}

func listRoutesTool() *mcp.Tool {
	return mcp.NewTool("list-routes",
		"List the application's HTTP routes with their methods, URIs, names, handlers, and middleware. Filter by method, path, or name. Use it before linking to a route or adding one.",
		listRoutes,
		mcp.Title("List routes"), mcp.ReadOnly(), mcp.Idempotent())
}

func listRoutes(ctx context.Context, in listRoutesInput) (*mcp.Response, error) {
	state, rejected := installedOn(ctx)
	if rejected != nil {
		return rejected, nil
	}
	routes := []routeInfo{}
	for _, route := range state.router.Routes() {
		if in.keeps(route) {
			routes = append(routes, toRouteInfo(route))
		}
	}

	return mcp.JSON(map[string]any{"routes": routes}), nil
}

func (in listRoutesInput) keeps(route web.Route) bool {
	method := strings.ToUpper(in.Method)
	if method != "" && len(route.Methods) > 0 && !slices.Contains(route.Methods, method) {
		return false
	}

	return strings.Contains(route.URI, in.Path) && strings.Contains(route.Name, in.Name)
}

func toRouteInfo(route web.Route) routeInfo {
	return routeInfo{
		Methods:    route.Methods,
		URI:        route.URI,
		Name:       route.Name,
		Domain:     route.Domain,
		Handler:    route.Handler,
		Middleware: route.Middleware,
	}
}
