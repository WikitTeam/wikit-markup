package wikitm

import (
	"regexp"
	"slices"
	"strings"
)

var iftagsPattern = &nestedPattern{
	head: regexp.MustCompile(`(?is)^\[\[iftags(\s[^\]]*)?\]\]`),
	end:  endTag("[[/iftags]]", ""),
}

var tagSeparator = regexp.MustCompile(`[, ]+`)

// iftagsRule. +tag all required, -tag none allowed, bare tags at least one.
// No tags listed = always shown. Page not saved yet (previews too) = never
// shown. Exact match, can nest.
func iftagsRule(p *parser) {
	p.replaceNested(iftagsPattern, func(m *nestedMatch) string {
		if p.collect {
			return m.body
		}
		if !p.opts.Page.Exists || !tagsMatch(strings.TrimSpace(m.head[1]), p.opts.Page.Tags) {
			return ""
		}
		return m.body
	})
}

func tagsMatch(spec string, tags []string) bool {
	if spec == "" {
		return true
	}
	var any []string
	for _, t := range tagSeparator.Split(spec, -1) {
		switch {
		case strings.HasPrefix(t, "+"):
			if !slices.Contains(tags, t[1:]) {
				return false
			}
		case strings.HasPrefix(t, "-"):
			if slices.Contains(tags, t[1:]) {
				return false
			}
		default:
			any = append(any, t)
		}
	}
	if len(any) == 0 {
		return true
	}
	for _, t := range any {
		if slices.Contains(tags, t) {
			return true
		}
	}
	return false
}
