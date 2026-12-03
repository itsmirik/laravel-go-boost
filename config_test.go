package boost_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func withSecrets(options *laravel.Options) {
	options.Config.App.Name = "Acme"
	options.Config.App.Key = "base64:dG9wLXNlY3JldC1hcHAta2V5"
	options.Config.Slack.BotToken = "xoxb-bot-token-value"
	options.Config.Tracing.Headers = map[string]string{"Authorization": "Bearer otlp-header-value"}
	options.Config.Database.Connections = map[string]config.Connection{
		"reporting": {URL: "sqlite::memory:?password=query-password-value"},
	}
	options.Config.Log.Channels = []config.LogChannel{{Name: "stderr"}}
}

func TestGetConfigReadsOneValue(t *testing.T) {
	client, _ := connect(t, withSecrets)

	client.CallTool("get-config", map[string]any{"key": "app.name"}).
		AssertOk().
		AssertSee(`"app.name":"Acme"`)
}

func TestGetConfigReadsEveryValueUnderAKey(t *testing.T) {
	client, _ := connect(t, withSecrets)

	client.CallTool("get-config", map[string]any{"key": "log"}).
		AssertOk().
		AssertSee(`"log.channels.0.name":"stderr"`).
		AssertDontSee(`"app.name"`)
}

func TestGetConfigHidesSecrets(t *testing.T) {
	client, _ := connect(t, withSecrets)

	for _, key := range []string{"app", "slack", "tracing", "database"} {
		t.Run(key, func(t *testing.T) {
			client.CallTool("get-config", map[string]any{"key": key}).
				AssertOk().
				AssertDontSee("dG9wLXNlY3JldC1hcHAta2V5").
				AssertDontSee("xoxb-bot-token-value").
				AssertDontSee("otlp-header-value").
				AssertDontSee("query-password-value")
		})
	}
	client.CallTool("get-config", map[string]any{"key": "app.key"}).
		AssertOk().
		AssertSee(`"app.key":"(hidden)"`)
}

func TestGetConfigSaysWhenAKeyIsUnknown(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("get-config", map[string]any{"key": "app.nope"}).
		AssertError().
		AssertSee("list-config-keys")
}

func TestListConfigKeysListsKeysWithoutValues(t *testing.T) {
	client, _ := connect(t, withSecrets)

	client.CallTool("list-config-keys", nil).
		AssertOk().
		AssertSee(`"app.name"`).
		AssertSee(`"database.url"`).
		AssertSee(`"slack.bot_token"`).
		AssertDontSee("Acme")
}

func TestListConfigKeysFiltersByPrefix(t *testing.T) {
	client, _ := connect(t, withSecrets)

	client.CallTool("list-config-keys", map[string]any{"prefix": "app."}).
		AssertOk().
		AssertSee(`"app.name"`).
		AssertDontSee(`"database.url"`)
}
