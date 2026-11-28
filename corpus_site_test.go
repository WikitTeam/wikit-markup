package wikitm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// corpusSite pretends to be the site the corpus was rendered on. Own pages
// come from kakushiPages, other sites from ../corpus/_includes.
//
// No live data for modules and users. They render empty and we remember
// they were asked for, so those pages can be filtered out.
type corpusSite struct {
	dir  string // ../corpus/<site>
	used *bool  // set when a module or a user was rendered
}

type corpusMeta struct {
	Include bool     `json:"include"`
	Modules []string `json:"modules"`
}

func readCorpusMeta(dir string) (corpusMeta, bool) {
	var m corpusMeta
	data, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err != nil || json.Unmarshal(data, &m) != nil {
		return m, false
	}
	return m, true
}

func newCorpusSite(dir string) corpusSite {
	return corpusSite{dir: dir, used: new(bool)}
}

func (c corpusSite) options() Options {
	o := caseOptions()
	o.Includes = c
	o.Modules = c
	o.Users = c
	return o
}

func (c corpusSite) IncludeSources(names []string) map[string]string {
	out := (&kakushiPages{}).IncludeSources(names)
	for _, n := range names {
		site, page, ok := strings.Cut(strings.TrimPrefix(n, ":"), ":")
		if !ok || !strings.HasPrefix(n, ":") || strings.EqualFold(site, "kakushi") {
			continue
		}
		name := strings.ReplaceAll(unixName(page), ":", "~")
		file := filepath.Join(filepath.Dir(c.dir), "_includes", strings.ToLower(site), name+".wikitm")
		if strings.EqualFold(site, filepath.Base(c.dir)) {
			// own pages are in the corpus itself
			file = filepath.Join(c.dir, name, "page.wikitm")
		}
		if src, err := os.ReadFile(file); err == nil {
			out[n] = string(src)
		}
	}
	return out
}

func (c corpusSite) IncludeError(name string) string {
	return (&kakushiPages{}).IncludeError(name)
}

// CSS module output goes to <head> on Wikidot, so it's not "used" for our
// purposes. Everything else is.
func (c corpusSite) RenderModule(name string, params map[string]string, body string) string {
	if !strings.EqualFold(name, "css") || params["show"] == "true" {
		*c.used = true
	}
	return ""
}

func (c corpusSite) ModuleHasBody(name string) bool {
	switch strings.ToLower(name) {
	case "css", "listpages", "listusers", "mailform":
		return true
	}
	return false
}

func (c corpusSite) ModuleIsInline(name string) bool { return false }

func (c corpusSite) RenderUser(name string, avatar bool) string {
	*c.used = true
	return (&kakushiPages{}).RenderUser(name, avatar)
}
