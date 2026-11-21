package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// Every line has to be a ": name" item and both tags at line start.
	galleryList = regexp.MustCompile(`(?im)^\[\[gallery(\s[^\]\n]*)?\]\]\n((?::[ \t]+\S[^\n]*\n)+)\[\[/gallery\]\]`)
	galleryItem = regexp.MustCompile(`^:[ \t]+(\S+)(.*)$`)
)

// anything else = thumbnail
var gallerySizes = map[string]bool{"square": true, "thumbnail": true, "small": true, "medium": true, "original": true}

// galleryRule, a ": name" list of files.
//
// No Wikidot lightbox script. We tag the box data-wikitm="gallery" and the
// links data-wikitm="gallery-view" and the host does the viewer.
// viewer="no"/"false" turns it off.
func galleryRule(p *parser) {
	p.replace(galleryList, func(m []string) string {
		size, viewer := p.galleryOptions(m[1])
		var items []string
		for _, line := range strings.Split(strings.TrimSuffix(m[2], "\n"), "\n") {
			items = append(items, p.galleryListItem(line, size, viewer))
		}
		return p.galleryBox(items)
	})
}

func (p *parser) galleryOptions(args string) (size string, viewer bool) {
	opts := options(args)
	size = opts["size"]
	if !gallerySizes[size] {
		size = "thumbnail"
	}
	return size, opts["viewer"] != "no" && opts["viewer"] != "false"
}

func (p *parser) galleryListItem(line, size string, viewer bool) string {
	m := galleryItem.FindStringSubmatch(line)
	if m == nil { // galleryList only passes lines that match
		return ""
	}
	name, opts := m[1], leadingOptions(m[2])
	var href, src string
	if strings.Contains(name, "://") {
		href, src = name, name
	} else {
		file := name
		if !strings.Contains(name, "/") {
			file = p.opts.Page.FullName + "/" + name
		}
		href, src = galleryFile(strings.TrimPrefix(file, "/"), size)
	}
	a := `<a href="` + specialChars(href) + `" class="with-lb"`
	if viewer {
		a += dataAttr("gallery-view")
	}
	return galleryItemHTML(size, a+`><img src="`+specialChars(src)+`" alt="`+specialChars(opts["alt"])+
		`" class="gallery-image-size-`+size+`" /></a>`)
}

func galleryFile(file, size string) (href, src string) {
	href = "/local--files/" + file
	if size == "original" {
		return href, href
	}
	return href, "/local--resized-images/" + file + "/" + size + ".jpg"
}

func galleryItemHTML(size, link string) string {
	return `<div class="gallery-item ` + size + `">` + "\n<table>\n<tr>\n<td>" + link + "</td>\n</tr>\n</table>\n</div>"
}

func (p *parser) galleryBox(items []string) string {
	p.galleries++
	n := p.galleries
	return "\n\n" + p.addToken(blockHTML(`<div class="gallery-box" id="gallery-box-`+strconv.Itoa(n)+`"`+dataAttr("gallery")+">\n"+
		strings.Join(items, "\n")+"\n</div>")) + "\n\n"
}
