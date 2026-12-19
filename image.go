package wikitm

import (
	"path"
	"regexp"
	"strings"
)

var (
	// [[image]], [[=image]], [[f<image]] etc.
	imageTag     = regexp.MustCompile(`(?is)\[\[(f?[<>=])?image\s+(.+?)\]\]`)
	imageLinkURL = regexp.MustCompile(`^(?:https?|ftp|gopher|news)://`)
	// these are shown directly, other local files use medium.jpg
	imageFormats = regexp.MustCompile(`(?i)\.(png|jpg|gif)$`)
)

var imageAttrs = []string{"class", "alt", "title", "style", "width", "height"}

var imageAligns = map[string]string{
	"=": "aligncenter", "<": "alignleft", ">": "alignright", "f<": "floatleft", "f>": "floatright",
}

// imageRule. "page/file.png" is another page's attachment, "file.png" this
// page's. Not png/jpg/gif -> show the resized medium copy, link the file.
// A bad link= kills the whole tag, it stays text.
//
// The line with an image never gets a <p>, wherever in the line it is.
func imageRule(p *parser) {
	p.replace(imageTag, func(m []string) string {
		align := m[1]
		src, args, _ := strings.Cut(m[2], " ")
		opts := options(args)
		newTab := false
		if s, ok := strings.CutPrefix(src, "*"); ok {
			src, newTab = s, true
		}
		link, hasLink := opts["link"]
		if l, ok := strings.CutPrefix(link, "*"); ok {
			link, newTab = l, true
		}
		if hasLink && strings.Contains(link, "://") && !imageLinkURL.MatchString(link) {
			return m[0]
		}
		// an img won't run it, still no reason to let it through
		if s := browserURL(src); strings.HasPrefix(s, "javascript:") || strings.HasPrefix(s, "vbscript:") {
			return m[0]
		}
		if !strings.Contains(src, "://") && p.localFileOff(src) {
			return m[0]
		}
		file := src
		if !strings.Contains(src, "://") {
			page := strings.TrimPrefix(src, "/")
			if !strings.Contains(src, "/") {
				page = p.opts.Page.FullName + "/" + src
			}
			if imageFormats.MatchString(src) {
				file = "/local--files/" + page
			} else {
				file = "/local--resized-images/" + page + "/medium.jpg"
				if !hasLink {
					link, hasLink = "/local--files/"+page, true
				}
			}
		}

		var b strings.Builder
		b.WriteString(`<img src="` + escaper.Replace(file) + `"`)
		for _, key := range imageAttrs {
			if v, ok := opts[key]; ok {
				b.WriteString(" " + key + `="` + escaper.Replace(v) + `"`)
			}
		}
		if _, ok := opts["alt"]; !ok {
			b.WriteString(` alt="` + escaper.Replace(path.Base(src)) + `"`)
		}
		if _, ok := opts["class"]; !ok {
			b.WriteString(` class="image"`)
		}
		b.WriteString(" />")
		out := b.String()
		if hasLink {
			href := link
			if !strings.Contains(link, "://") {
				href = "/" + strings.TrimLeft(link, "/")
			}
			target := ""
			if newTab {
				target = ` target="_blank"`
			}
			out = `<a href="` + escaper.Replace(href) + `"` + target + ">" + out + "</a>"
		}
		if align == "" {
			return p.addToken(blockHTML(out))
		}
		return "\n\n" + p.addToken(blockHTML(`<div class="image-container `+imageAligns[align]+`">`+out+"</div>")) + "\n\n"
	})
}
