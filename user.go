package wikitm

import (
	"regexp"
	"strings"
)

// Users renders [[user]] tags.
type Users interface {
	// avatar is for [[*user name]]. Unknown users, "anonymous" etc. are
	// up to the host. Output goes in untouched, after Tidy.
	RenderUser(name string, avatar bool) string
}

var userTag = regexp.MustCompile(`(?i)\[\[(\*)?user ([^\]]+)\]\]`)

// no host, just the name
func userRule(p *parser) {
	p.replace(userTag, func(m []string) string {
		name := strings.TrimSpace(m[2])
		if p.opts.Users == nil {
			return p.addToken(plainText(name))
		}
		return p.addToken(moduleOutput{get: once(func() string {
			return p.opts.Users.RenderUser(name, m[1] == "*")
		})})
	})
}
