package boost

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	mcp "github.com/itsmirik/laravel-go-mcp"
)

const (
	defaultDocSections = 5
	maxDocSections     = 20
	// maxSectionLength keeps one long section from filling the agent's context.
	maxSectionLength = 3000
	// headingWeight makes a term in a section's heading count more than one
	// in its body.
	headingWeight = 20
	// bodyHitCap stops a long section that repeats a common word, such as
	// "routes", from outranking the section that is about the query.
	bodyHitCap = 3
	// allTermsBonus ranks sections that hold every term above those that
	// hold only some.
	allTermsBonus = 10
	// phraseBonus ranks a section whose heading holds the whole query first.
	phraseBonus = 30
	// pageWeight prefers the page named after a term, such as middleware.md
	// for "middleware", over pages that only mention it.
	pageWeight = 15
)

type searchDocsInput struct {
	Query string `json:"query" jsonschema:"What to look for in the Laravel for Go docs, such as \"route model binding\" or \"queue retries\"."`
	Limit int    `json:"limit,omitempty" jsonschema:"The most sections to return, 1 to 20. Defaults to 5."`
}

func (in *searchDocsInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.Query, rule.Required),
		rule.Field(&in.Limit, rule.Min(0), rule.Max(maxDocSections)),
	)
}

// section is the text under one heading of a docs page.
type section struct {
	file    string
	heading string
	body    string
}

type scoredSection struct {
	section
	score int
}

func searchDocsTool() *mcp.Tool {
	return mcp.NewTool("search-docs",
		"Search the Laravel for Go docs for the exact framework version the application uses. Use it before writing code with a framework feature: Laravel for Go is new and differs from Laravel for PHP.",
		searchDocs,
		mcp.Title("Search docs"), mcp.ReadOnly(), mcp.Idempotent())
}

func searchDocs(_ context.Context, in searchDocsInput) (*mcp.Response, error) {
	build, ok := debug.ReadBuildInfo()
	dir := ""
	if ok {
		dir = docsDir(build, moduleCache())
	}
	pages, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if dir == "" || err != nil || len(pages) == 0 {
		return mcp.Error("The Laravel for Go docs weren't found. Run `go mod download go.laravel.com` in the application's directory."), nil
	}
	limit := cmp.Or(in.Limit, defaultDocSections)
	found, err := rankSections(pages, queryTerms(in.Query), limit)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return mcp.Text("No docs match " + in.Query + ". Try other words."), nil
	}

	return mcp.Text(formatSections(found)), nil
}

// docsDir returns where the framework version in build keeps its docs: the
// directory a local replace names, or the version's module cache directory.
// It returns "" when build doesn't include the framework.
func docsDir(build *debug.BuildInfo, cache string) string {
	for _, dep := range build.Deps {
		if dep.Path != frameworkModule {
			continue
		}
		if dep.Replace != nil && dep.Replace.Version == "" {
			return filepath.Join(dep.Replace.Path, "docs")
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}

		return filepath.Join(cache, dep.Path+"@"+dep.Version, "docs")
	}

	return ""
}

// moduleCache returns Go's module cache directory, as `go env GOMODCACHE`
// would, without needing the go command.
func moduleCache() string {
	if cache := os.Getenv("GOMODCACHE"); cache != "" {
		return cache
	}
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		return filepath.Join(filepath.SplitList(gopath)[0], "pkg", "mod")
	}
	home, _ := os.UserHomeDir()

	return filepath.Join(home, "go", "pkg", "mod")
}

func queryTerms(query string) []string {
	return slices.DeleteFunc(strings.Fields(strings.ToLower(query)), func(term string) bool { return len(term) < 2 })
}

func rankSections(pages []string, terms []string, limit int) ([]scoredSection, error) {
	var found []scoredSection
	for _, page := range pages {
		content, err := os.ReadFile(page)
		if err != nil {
			return nil, fmt.Errorf("reading docs page: %w", err)
		}
		for _, s := range sections(filepath.Base(page), string(content)) {
			if score := scoreSection(s, terms); score > 0 {
				found = append(found, scoredSection{section: s, score: score})
			}
		}
	}
	slices.SortStableFunc(found, func(a, b scoredSection) int { return cmp.Compare(b.score, a.score) })

	return found[:min(limit, len(found))], nil
}

func scoreSection(s section, terms []string) int {
	heading, body := strings.ToLower(s.heading), strings.ToLower(s.body)
	page := strings.TrimSuffix(strings.ToLower(s.file), ".md")
	score, matched := 0, 0
	for _, term := range terms {
		hits := min(strings.Count(body, term), bodyHitCap)
		if strings.Contains(heading, term) {
			hits += headingWeight
		}
		if hits > 0 && strings.Contains(page, term) {
			hits += pageWeight
		}
		if hits > 0 {
			matched++
		}
		score += hits
	}
	if score == 0 {
		return 0
	}
	if matched == len(terms) {
		score += allTermsBonus
	}
	if strings.Contains(heading, strings.Join(terms, " ")) {
		score += phraseBonus
	}

	return score
}

// sections splits a markdown page at its headings, ignoring lines inside
// code fences, such as shell comments, that look like headings.
func sections(file, content string) []section {
	var found []section
	var body strings.Builder
	heading, fenced := "", false
	flush := func() {
		if heading != "" || strings.TrimSpace(body.String()) != "" {
			found = append(found, section{file: file, heading: heading, body: strings.TrimSpace(body.String())})
		}
		body.Reset()
	}
	for line := range strings.Lines(content) {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(line, "#") {
			flush()
			heading = strings.TrimSpace(strings.TrimLeft(line, "#"))

			continue
		}
		body.WriteString(line)
	}
	flush()

	return found
}

func formatSections(found []scoredSection) string {
	var b strings.Builder
	for i, s := range found {
		if i > 0 {
			b.WriteString("\n\n")
		}
		body := s.body
		if len(body) > maxSectionLength {
			body = strings.ToValidUTF8(body[:maxSectionLength], "") + "\n…(cut: read the whole page for more)"
		}
		fmt.Fprintf(&b, "## %s › %s\n\n%s", s.file, s.heading, body)
	}

	return b.String()
}
