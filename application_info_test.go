package boost_test

import (
	"runtime"
	"testing"

	laravel "go.laravel.com"
)

func TestApplicationInfoDescribesTheApp(t *testing.T) {
	client, _ := connect(t, func(options *laravel.Options) {
		options.Config.App.Name = "Acme"
		options.Config.App.Key = "base64:c2VjcmV0LWtleS10aGF0LW11c3Qtbm90LWxlYWs="
	})

	client.CallTool("application-info", nil).
		AssertOk().
		AssertSee(`"name":"Acme"`).
		AssertSee(`"go_version":"` + runtime.Version() + `"`).
		AssertSee(`"framework_version":"v0.1.1"`).
		AssertSee(`"database_driver":"sqlite"`).
		AssertSee(`"path":"github.com/itsmirik/laravel-go-mcp"`).
		AssertDontSee("c2VjcmV0")
}
