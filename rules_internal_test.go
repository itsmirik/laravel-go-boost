package boost

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestFrontmatterPaths(t *testing.T) {
	cases := map[string][]string{
		"---\npaths:\n  - 'a/**'\n  - \"b/*.go\"\n  - c\n---\n# X\n": {"a/**", "b/*.go", "c"},
		"---\npaths: ['a/**', b]\n---\n":                             {"a/**", "b"},
		"---\npaths:\n  - 'it''s'\ntitle: x\n---\n":                  {"it's"},
		"# No frontmatter\n":                                         nil,
		"---\npaths:\n  - a\n":                                       nil,
	}
	for content, want := range cases {
		if got := frontmatterPaths(content); !slices.Equal(got, want) {
			t.Errorf("frontmatterPaths(%q) = %q, want %q", content, got, want)
		}
	}
}

func TestSlugFor(t *testing.T) {
	cases := map[string][]string{
		"posts":            {"posts"},
		"http-controllers": {"Http", "Controllers"},
		"posts-go":         {"posts", "*.go"},
		"blog-post":        {"BlogPost"},
		"":                 {"**"},
	}
	for want, segments := range cases {
		if got := slugFor(segments); got != want {
			t.Errorf("slugFor(%q) = %q, want %q", segments, got, want)
		}
	}
}

func TestNewPathTriesLongerNamesThenNumbers(t *testing.T) {
	r := ruleRepository{base: t.TempDir()}
	taken := func(names ...string) []ruleFile {
		var files []ruleFile
		for _, name := range names {
			files = append(files, ruleFile{path: filepath.Join(r.dir(), name)})
		}
		return files
	}

	if got := filepath.Base(r.newPath("handlers/posts/**", taken("posts.md"))); got != "handlers-posts.md" {
		t.Fatalf("newPath = %s, want handlers-posts.md", got)
	}
	if got := filepath.Base(r.newPath("handlers/posts/**", taken("posts.md", "handlers-posts.md"))); got != "handlers-posts-2.md" {
		t.Fatalf("newPath = %s, want handlers-posts-2.md", got)
	}
	if got := filepath.Base(r.newPath("**", nil)); got != "general.md" {
		t.Fatalf("newPath(**) = %s, want general.md", got)
	}
	if got := filepath.Base(r.newPath("index/*.go", nil)); got != "index-go.md" {
		t.Fatalf("newPath(index/*.go) = %s, want index-go.md, never the index's name", got)
	}
}
