package boost_test

import (
	"strings"
	"testing"
)

func TestSearchDocsFindsTheMatchingSection(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("search-docs", map[string]any{"query": "listing your routes"}).
		AssertOk().
		AssertSee("routing.md").
		AssertSee("Listing your routes").
		AssertSee("route:list")
}

func TestSearchDocsRanksAMatchingHeadingFirst(t *testing.T) {
	client, _ := connect(t)

	result := client.CallTool("search-docs", map[string]any{"query": "named routes", "limit": 1}).AssertOk()

	if text := textOf(result); !strings.HasPrefix(text, "## routing.md › Named routes") {
		t.Fatalf("top section = %.80q, want routing.md › Named routes", text)
	}
}

func TestSearchDocsPrefersThePageNamedAfterTheQuery(t *testing.T) {
	client, _ := connect(t)

	result := client.CallTool("search-docs", map[string]any{"query": "middleware", "limit": 1}).AssertOk()

	if text := textOf(result); !strings.HasPrefix(text, "## middleware.md") {
		t.Fatalf("top section = %.80q, want one from middleware.md", text)
	}
}

func TestSearchDocsLimitsTheSections(t *testing.T) {
	client, _ := connect(t)

	result := client.CallTool("search-docs", map[string]any{"query": "database", "limit": 2}).AssertOk()

	if sections := strings.Count(textOf(result), "\n## "); sections > 2 {
		t.Fatalf("got %d sections, want at most 2", sections)
	}
}

func TestSearchDocsSaysWhenNothingMatches(t *testing.T) {
	client, _ := connect(t)

	client.CallTool("search-docs", map[string]any{"query": "zzqqxxnotaword"}).
		AssertOk().
		AssertSee("No docs match")
}
