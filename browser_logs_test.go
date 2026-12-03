package boost_test

import (
	"strings"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	boost "github.com/itsmirik/laravel-go-boost"
)

const page = "<html><head><title>Home</title></head><body>Hello</body></html>"

// withPages installs Boost's package and HTML and JSON routes in env, with
// logs under a temporary base path.
func withPages(t *testing.T, env config.Environment) func(options *laravel.Options) {
	t.Helper()
	base := t.TempDir()

	return func(options *laravel.Options) {
		options.Config.App.Env = env
		options.Config.App.BasePath = base
		options.Packages = append(options.Packages, boost.New())
		options.Views = fstest.MapFS{"home.html": {Data: []byte(`<html><head><title>{{.Title}}</title></head><body>View</body></html>`)}}
		options.Routes = laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/", func(*web.Request) *web.Response { return web.HTML(page) })
				route.Get("/view", func(*web.Request) *web.Response { return web.View("home", map[string]string{"Title": "Rendered"}) })
				route.Get("/data", func(*web.Request) *web.Response { return web.JSON(map[string]string{"head": "</head>"}) })
			},
		}
	}
}

func TestBrowserLoggerIsInjectedIntoHTMLPagesInLocal(t *testing.T) {
	_, app := connect(t, withPages(t, config.Local))

	body := app.Get("/").AssertOK().Body

	if !strings.Contains(body, "/_boost/browser-logs") || !strings.Contains(body, "<title>Home</title>") {
		t.Fatalf("page = %s, want the browser logger and the original head", body)
	}
	if strings.Index(body, "/_boost/browser-logs") > strings.Index(body, "</head>") {
		t.Fatalf("the browser logger isn't inside <head>: %s", body)
	}
}

func TestBrowserLoggerIsInjectedIntoRenderedViews(t *testing.T) {
	_, app := connect(t, withPages(t, config.Local))

	app.Get("/view").AssertOK().AssertSee("<title>Rendered</title>").AssertSee("/_boost/browser-logs")
}

func TestBrowserLoggerLeavesOtherResponsesAlone(t *testing.T) {
	_, app := connect(t, withPages(t, config.Local))

	app.Get("/data").AssertOK().AssertDontSee("_boost")
}

func TestBrowserLoggerIsOffOutsideLocal(t *testing.T) {
	_, app := connect(t, withPages(t, config.Testing))

	app.Get("/").AssertOK().AssertDontSee("_boost")
	app.PostJSON("/_boost/browser-logs", map[string]any{"logs": []any{}}).AssertNotFound()
}

func TestBrowserLogsReadsWhatThePageReported(t *testing.T) {
	client, app := connect(t, withPages(t, config.Local))

	app.PostJSON("/_boost/browser-logs", map[string]any{"logs": []map[string]any{
		{"level": "error", "message": "TypeError: x is undefined", "url": "http://localhost/"},
		{"level": "warn", "message": "deprecated prop"},
	}}).AssertNoContent()

	client.CallTool("browser-logs", nil).
		AssertOk().
		AssertSee("TypeError: x is undefined").
		AssertSee("deprecated prop")
}

func TestBrowserLogsRejectsAnUnknownLevel(t *testing.T) {
	client, app := connect(t, withPages(t, config.Local))

	app.PostJSON("/_boost/browser-logs", map[string]any{"logs": []map[string]any{{"level": "<script>", "message": "x"}}}).
		AssertNoContent()

	client.CallTool("browser-logs", nil).AssertOk().AssertDontSee("<script>")
}

func TestBrowserLogsSaysWhenItIsOff(t *testing.T) {
	client, _ := connect(t, withPages(t, config.Testing))

	client.CallTool("browser-logs", nil).AssertError().AssertSee("APP_ENV=local")
}
