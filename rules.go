package boost

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"go.laravel.com/str"
)

const (
	rulesDir   = ".ai/rules"
	rulesIndex = "index.md"
)

// ruleFile is a rule file and the globs its frontmatter says it covers.
type ruleFile struct {
	path  string
	paths []string
}

// ruleRepository keeps a project's rules in .ai/rules, in the format
// laravel/boost uses, so PHP and Go projects share it: one Markdown file per
// glob, with the glob in YAML frontmatter, and an index of every file.
type ruleRepository struct {
	base string
}

func (r ruleRepository) dir() string { return filepath.Join(r.base, filepath.FromSlash(rulesDir)) }

// write records a rule for glob and returns the file it went to.
func (r ruleRepository) write(glob, title, note string) (string, error) {
	files, err := r.files()
	if err != nil {
		return "", err
	}
	path, existing := r.target(glob, files)
	content := ""
	if existing {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		content = string(data)
	} else {
		heading := str.Headline(strings.TrimSuffix(filepath.Base(path), ".md"))
		content = fmt.Sprintf("---\npaths:\n  - %s\n---\n\n# %s\n", yamlQuote(glob), heading)
		files = append(files, ruleFile{path: path, paths: []string{glob}})
	}
	content = strings.TrimRight(content, "\n") + "\n\n## " + title + "\n" + note + "\n"
	if err := writeFile(path, []byte(content)); err != nil {
		return "", err
	}

	return path, r.writeIndex(files)
}

// target returns the file that already covers exactly glob, preferring the
// shallowest, or a new file named after glob.
func (r ruleRepository) target(glob string, files []ruleFile) (string, bool) {
	var matches []ruleFile
	for _, f := range files {
		if slices.Equal(f.paths, []string{glob}) {
			matches = append(matches, f)
		}
	}
	if len(matches) > 0 {
		shallowest := slices.MinFunc(matches, func(a, b ruleFile) int {
			return cmp.Compare(strings.Count(r.relative(a.path), "/"), strings.Count(r.relative(b.path), "/"))
		})

		return shallowest.path, true
	}

	return r.newPath(glob, files), false
}

// newPath names a new rule file after glob's last meaningful directories,
// such as posts.md for handlers/posts/**, trying longer names, then numbered
// ones, until one is free.
func (r ruleRepository) newPath(glob string, files []ruleFile) string {
	all := segments(glob)
	meaningful := slices.DeleteFunc(slices.Clone(all), func(s string) bool { return strings.ContainsAny(s, "*.") })
	if len(meaningful) == 0 {
		meaningful = all
	}
	candidates := []string{slugFor(lastN(meaningful, 1)), slugFor(lastN(all, 2))}
	for take := 2; take <= len(meaningful); take++ {
		candidates = append(candidates, slugFor(lastN(meaningful, take)))
	}
	candidates = slices.Compact(slices.DeleteFunc(candidates, func(s string) bool { return s == "" }))
	if len(candidates) == 0 {
		candidates = []string{"general"}
	}
	taken := func(path string) bool {
		_, err := os.Stat(path)

		return filepath.Base(path) == rulesIndex || err == nil || slices.ContainsFunc(files, func(f ruleFile) bool { return f.path == path })
	}
	for _, candidate := range candidates {
		if path := filepath.Join(r.dir(), candidate+".md"); !taken(path) {
			return path
		}
	}
	last := candidates[len(candidates)-1]
	for suffix := 2; ; suffix++ {
		if path := filepath.Join(r.dir(), fmt.Sprintf("%s-%d.md", last, suffix)); !taken(path) {
			return path
		}
	}
}

// files returns every rule file, except the index.
func (r ruleRepository) files() ([]ruleFile, error) {
	var files []ruleFile
	err := filepath.WalkDir(r.dir(), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return filepath.SkipAll
			}

			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" || path == filepath.Join(r.dir(), rulesIndex) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files = append(files, ruleFile{path: path, paths: frontmatterPaths(string(data))})

		return nil
	})

	return files, err
}

// writeIndex lists every rule file with the globs it covers.
func (r ruleRepository) writeIndex(files []ruleFile) error {
	indexed := slices.DeleteFunc(slices.Clone(files), func(f ruleFile) bool { return len(f.paths) == 0 })
	slices.SortFunc(indexed, func(a, b ruleFile) int { return cmp.Compare(r.relative(a.path), r.relative(b.path)) })
	table := "No rules recorded yet."
	if len(indexed) > 0 {
		rows := []string{"| Applies to | Rule file |", "| --- | --- |"}
		for _, f := range indexed {
			rows = append(rows, "| "+strings.Join(f.paths, ", ")+" | "+r.relative(f.path)+" |")
		}
		table = strings.Join(rows, "\n")
	}
	body := "# Project Rules Index\n\n" +
		"Before planning or editing, check every row for a glob matching the file's path and read every matching rule file. A file may match multiple rows.\n\n" +
		table + "\n"

	return writeFile(filepath.Join(r.dir(), rulesIndex), []byte(body))
}

// relative returns path relative to the project, with forward slashes.
func (r ruleRepository) relative(path string) string {
	path = filepath.ToSlash(path)
	base := strings.TrimSuffix(filepath.ToSlash(r.base), "/") + "/"

	return strings.TrimLeft(strings.TrimPrefix(path, base), "/")
}

func segments(glob string) []string {
	return slices.DeleteFunc(strings.Split(glob, "/"), func(s string) bool { return s == "" })
}

func lastN(items []string, n int) []string {
	return items[max(len(items)-n, 0):]
}

// slugFor names a file after glob segments, as laravel/boost does.
func slugFor(segments []string) string {
	words := make([]string, 0, len(segments))
	for _, s := range segments {
		if strings.ContainsAny(s, "*.") {
			words = append(words, strings.ToLower(strings.ReplaceAll(s, ".", " ")))
		} else {
			words = append(words, str.Snake(s))
		}
	}

	return slug(strings.Join(words, " "))
}

// slug lowercases s and joins its letters and digits with dashes, as
// Laravel's Str::slug does.
func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		case r == ' ' || r == '-' || r == '_':
			dash = true
		}
	}

	return b.String()
}

// frontmatterPaths reads the paths list from a rule file's YAML
// frontmatter, in the block or flow style laravel/boost writes.
func frontmatterPaths(content string) []string {
	rest, ok := strings.CutPrefix(content, "---\n")
	if !ok {
		return nil
	}
	front, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return nil
	}
	var paths []string
	inPaths := false
	for line := range strings.SplitSeq(front, "\n") {
		trimmed := strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(trimmed, "paths:"); ok {
			value = strings.TrimSpace(value)
			inPaths = value == ""
			if strings.HasPrefix(value, "[") {
				for item := range strings.SplitSeq(strings.Trim(value, "[]"), ",") {
					paths = append(paths, yamlUnquote(item))
				}
			}

			continue
		}
		if item, ok := strings.CutPrefix(trimmed, "- "); ok && inPaths {
			paths = append(paths, yamlUnquote(item))
		} else if trimmed != "" && !strings.HasPrefix(line, " ") {
			inPaths = false
		}
	}

	return paths
}

func yamlQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func yamlUnquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}

	return s
}
