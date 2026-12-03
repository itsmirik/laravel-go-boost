package boost

import (
	"path/filepath"
	"runtime/debug"
	"testing"
)

func TestDocsDirUsesTheModuleCacheVersion(t *testing.T) {
	build := &debug.BuildInfo{Deps: []*debug.Module{{Path: "go.laravel.com", Version: "v0.1.1"}}}

	got := docsDir(build, "/cache")

	if want := filepath.Join("/cache", "go.laravel.com@v0.1.1", "docs"); got != want {
		t.Fatalf("docsDir = %q, want %q", got, want)
	}
}

func TestDocsDirFollowsALocalReplace(t *testing.T) {
	build := &debug.BuildInfo{Deps: []*debug.Module{{Path: "go.laravel.com", Version: "v0.1.1", Replace: &debug.Module{Path: "../go-framework"}}}}

	if got, want := docsDir(build, "/cache"), filepath.Join("../go-framework", "docs"); got != want {
		t.Fatalf("docsDir = %q, want %q", got, want)
	}
}

func TestDocsDirIsEmptyWithoutTheFramework(t *testing.T) {
	if got := docsDir(&debug.BuildInfo{}, "/cache"); got != "" {
		t.Fatalf("docsDir = %q, want empty", got)
	}
}

func TestSectionsSkipHeadingsInsideCodeFences(t *testing.T) {
	doc := "# Title\nintro\n```sh\n# not a heading\n```\n## Real\nbody\n"

	got := sections("guide.md", doc)

	if len(got) != 2 || got[0].heading != "Title" || got[1].heading != "Real" {
		t.Fatalf("sections = %+v, want Title and Real", got)
	}
}
