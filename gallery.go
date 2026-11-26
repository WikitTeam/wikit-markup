package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// List form. Every line has to be a ": name" item and both tags at line
	// start, otherwise it's just the start tag (galleryHead).
	galleryList = regexp.MustCompile(`(?im)^\[\[gallery(\s[^\]\n]*)?\]\]\n((?::[ \t]+\S[^\n]*\n)+)\[\[/gallery\]\]`)
	galleryHead = regexp.MustCompile(`(?im)^\[\[gallery(\s[^\]\n]*)?\]\]`)
	galleryItem = regexp.MustCompile(`^:[ \t]+(\S+)(.*)$`)
)

// anything else = thumbnail
var gallerySizes = map[string]bool{"square": true, "thumbnail": true, "small": true, "medium": true, "original": true}

// galleryRule, either the page's attachments or a ": name" list.
//
// No Wikidot lightbox script. We tag the box data-wikitm="gallery" and the
// links data-wikitm="gallery-view" and the host does the viewer.
// viewer="no"/"false" turns it off, "*name" opens in a new tab instead.
//
// The attachment form is a bit different on Wikidot. No classes on links
// and images, and the viewer links go to medium.jpg instead of the file.
//
// TODO not checked on Wikidot yet: page with images and other files mixed,
// are the non-images skipped? (host filters for now)
func galleryRule(p *parser) {
	p.replace(galleryList, func(m []string) string {
		size, viewer := p.galleryOptions(m[1])
		var items []string
		for _, line := range strings.Split(strings.TrimSuffix(m[2], "\n"), "\n") {
			if item := p.galleryListItem(line, size, viewer); item != "" {
				items = append(items, item)
			}
		}
		return p.galleryBox(items)
	})
	p.replace(galleryHead, func(m []string) string {
		size, viewer := p.galleryOptions(m[1])
		if !p.opts.Page.Exists {
			return p.galleryError("gallery-no-page")
		}
		var names []string
		if p.opts.Files != nil {
			names = p.opts.Files.Images(p.opts.Page.FullName)
		}
		if len(names) == 0 {
			return p.galleryError("gallery-no-images")
		}
		var items []string
		for _, name := range names {
			file := p.opts.Page.FullName + "/" + name
			resized := "/local--resized-images/" + file + "/"
			href, src := "/local--files/"+file, resized+size+".jpg"
			if viewer {
				href = resized + "medium.jpg"
			}
			if size == "original" {
				src = resized + "medium.jpg"
			}
			a := `<a href="` + specialChars(href) + `"`
			if viewer {
				a += hookAttr("gallery-view")
			}
			items = append(items, galleryItemHTML(size, a+`><img src="`+specialChars(src)+`" alt="" /></a>`))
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

func (p *parser) galleryError(id string) string {
	return "\n\n" + p.addToken(blockHTML(`<div class="error-block">`+escaper.Replace(p.msg(id))+"</div>")) + "\n\n"
}

func (p *parser) galleryListItem(line, size string, viewer bool) string {
	m := galleryItem.FindStringSubmatch(line)
	if m == nil { // galleryList only passes lines that match
		return ""
	}
	name, opts := m[1], leadingOptions(m[2])
	target := ""
	if n, ok := strings.CutPrefix(name, "*"); ok {
		name, target = n, "_blank"
	}
	var href, src string
	if strings.Contains(name, "://") {
		// link= is ignored for URLs. Only web ones, "javascript://" isn't
		// an item
		if !imageLinkURL.MatchString(strings.ToLower(name)) {
			return ""
		}
		href, src = name, name
	} else {
		file := name
		if !strings.Contains(name, "/") {
			file = p.opts.Page.FullName + "/" + name
		}
		href, src = galleryFile(strings.TrimPrefix(file, "/"), size)
		if link, ok := opts["link"]; ok {
			l, star := strings.CutPrefix(link, "*")
			// a bad link is dropped, the item links its file
			if galleryLinkOK(l) {
				href = strings.ReplaceAll(l, " ", "%20")
				if star {
					target = "_blank"
				}
			}
		}
	}
	a := `<a href="` + specialChars(href) + `"`
	if target != "" {
		a += ` target="` + target + `"`
	} else {
		a += ` class="with-lb"`
		if viewer {
			a += hookAttr("gallery-view")
		}
	}
	return galleryItemHTML(size, a+`><img src="`+specialChars(src)+`" alt="`+specialChars(opts["alt"])+
		`" class="gallery-image-size-`+size+`" /></a>`)
}

func galleryLinkOK(link string) bool {
	if strings.Contains(link, "://") {
		return imageLinkURL.MatchString(strings.ToLower(link))
	}
	s := strings.ToLower(strings.TrimSpace(link))
	return !strings.HasPrefix(s, "javascript:") && !strings.HasPrefix(s, "vbscript:") && !strings.HasPrefix(s, "data:")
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
	n := p.galleries
	p.galleries++
	return "\n\n" + p.addToken(blockHTML(`<div class="gallery-box" id="gallery-box-`+strconv.Itoa(n)+`"`+hookAttr("gallery")+">\n"+
		strings.Join(items, "\n")+"\n</div>")) + "\n\n"
}
