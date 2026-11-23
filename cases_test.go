package wikitm

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/WikitTeam/wikit-markup/normalize"
)

// update rewrites the list of passing cases (go test -run TestCases -update)
var update = flag.Bool("update", false, "rewrite testdata/cases/PASSING")

// testdata/cases/<group>/.../<name>.wikitm, expected output in <name>.html
type testCase struct {
	name   string // path below testdata/cases without ".wikitm"
	source string
	want   string
}

// no .html yet = skipped
func loadCases(t *testing.T, dir string) []testCase {
	t.Helper()
	var cases []testCase
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".wikitm") {
			return nil
		}
		base := strings.TrimSuffix(path, ".wikitm")
		want, err := os.ReadFile(base + ".html")
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, base)
		if err != nil {
			return err
		}
		cases = append(cases, testCase{
			name:   filepath.ToSlash(name),
			source: string(source),
			want:   string(want),
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return cases
}

func readPassing(t *testing.T, file string) []string {
	t.Helper()
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// TestCases only fails on regressions, cases listed in PASSING. Other
// mismatches just get logged (-v). Run with -update after fixing stuff.
func TestCases(t *testing.T) {
	dir := filepath.Join("testdata", "cases")
	passingFile := filepath.Join(dir, "PASSING")
	localFile := filepath.Join(dir, localCases, "PASSING")
	cases := loadCases(t, dir)
	if len(cases) == 0 {
		t.Skip("no cases with expected output in testdata/cases")
	}
	before := append(readPassing(t, passingFile), readPassing(t, localFile)...)

	var passing []string
	for _, c := range cases {
		got := normalize.HTML(caseOptions().Render(c.source))
		want := normalize.HTML(c.want)
		if got == want {
			passing = append(passing, c.name)
			continue
		}
		if slices.Contains(before, c.name) {
			t.Errorf("%s passed before but now fails\n got:\n%s\nwant:\n%s", c.name, got, want)
			continue
		}
		t.Logf("%s\nsource:\n%s\n got:\n%s\nwant:\n%s\n", c.name, c.source, got, want)
	}
	logRate(t, "cases", passing, cases, func(name string) bool { return true })
	// separate count for the extra dir
	logRate(t, "local", passing, cases, isLocal)

	if *update {
		var shared, local []string
		for _, name := range passing {
			if isLocal(name) {
				local = append(local, name)
			} else {
				shared = append(shared, name)
			}
		}
		writePassing(t, passingFile, shared)
		if len(local) > 0 {
			writePassing(t, localFile, local)
		}
	}
}

// not in git, has its own PASSING
const localCases = "3"

func isLocal(name string) bool { return strings.HasPrefix(name, localCases+"/") }

func writePassing(t *testing.T, file string, names []string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(strings.Join(names, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func logRate(t *testing.T, label string, passing []string, cases []testCase, include func(name string) bool) {
	t.Helper()
	pass, total := 0, 0
	for _, c := range cases {
		if !include(c.name) {
			continue
		}
		total++
		if slices.Contains(passing, c.name) {
			pass++
		}
	}
	if total > 0 {
		t.Logf("%s: %d/%d match (%.1f%%)", label, pass, total, 100*float64(pass)/float64(total))
	}
}
