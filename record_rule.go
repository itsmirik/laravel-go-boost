package boost

import (
	"context"
	"strings"

	"go.laravel.com/config"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

const recordRuleDescription = `Record a durable project rule in the shared, committed markdown notes in .ai/rules, grouped by area. ` +
	`Only call this when the user explicitly asks for a rule to be recorded, remembered, or documented. ` +
	`Instructions for the work at hand are not rules, no matter how emphatic: "remove this typo", "use X here", and "don't do that again" are work to do, not rules to record. ` +
	`A rule constrains future work across many files; it never describes a single fix. ` +
	`Never call this on your own initiative, as a byproduct of a change, or to summarize what you just did. When in doubt, do not call it. ` +
	`Pass a glob for the files it applies to (e.g. handlers/posts/** or models/*.go). Keep the note to a few lines. ` +
	`Do not record secrets, transient state, or anything already obvious from the code. ` +
	`Use this rather than your native memory or notes tool, because only .ai/rules is shared with the team and persists in the repo.`

type recordRuleInput struct {
	Glob  string `json:"glob" jsonschema:"Glob for the files this rule applies to, for example \"handlers/posts/**\" or \"models/*.go\". Rules with the same glob share a file, and the glob is how agents find them later."`
	Title string `json:"title" jsonschema:"A short, specific heading, for example \"Scope post queries by tenant\"."`
	Note  string `json:"note" jsonschema:"A few lines stating the rule plainly. No essays."`
}

func recordRuleTool() *mcp.Tool {
	return mcp.NewTool("record-rule", recordRuleDescription, recordRule, mcp.Title("Record rule"))
}

func recordRule(ctx context.Context, in recordRuleInput) (*mcp.Response, error) {
	rules := ruleRepository{base: config.From(ctx).App.BasePath}
	glob := strings.TrimSpace(in.Glob)
	if glob != "" {
		glob = rules.relative(glob)
	}
	title := strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(in.Title))
	note := strings.TrimSpace(in.Note)
	var missing []string
	for _, field := range []struct{ name, value string }{{"glob", glob}, {"title", title}, {"note", note}} {
		if field.value == "" {
			missing = append(missing, field.name)
		}
	}
	if len(missing) > 0 {
		return mcp.Error("A rule needs a non-empty glob, title, and note. Missing or empty: " + strings.Join(missing, ", ") + "."), nil
	}
	path, err := rules.write(glob, title, note)
	if err != nil {
		return nil, err
	}

	return mcp.Text("Recorded rule in " + rules.relative(path) + ": " + title + "."), nil
}
