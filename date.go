package wikitm

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var dateTag = regexp.MustCompile(`(?i)\[\[date\s+([^\s\]]+)(\s[^\]]*)?\]\]`)

// dateRule isn't Wikidot's [[date]]. Takes a unix
// timestamp, 2024-02-18 or 2024/02/18 with optional time and offset, or
// now / ".". Can't parse it -> stays text.
//
// tz= is for times without an offset. format= is only passed on to the JS.
// The span text is y.m.d, the frontend
// rewrites it in the reader's timezone anyway.
func dateRule(p *parser) {
	p.replace(dateTag, func(m []string) string {
		d, ok := parseDate(m[1])
		if !ok {
			return m[0]
		}
		opts := options(m[2])
		if tz, given := opts["tz"]; given {
			off, ok := parseOffset(tz)
			if !ok || d.zoned {
				return m[0]
			}
			d.t = time.Date(d.t.Year(), d.t.Month(), d.t.Day(), d.t.Hour(), d.t.Minute(), d.t.Second(), 0,
				time.FixedZone("", off))
			d.zoned = true
		}
		hover := true
		if h, given := opts["hover"]; given {
			hover = isOn(h)
		}
		format := opts["format"]
		if format == "" {
			format = d.defaultFormat()
		}
		attrs := ` data-format="` + escaper.Replace(format) + `" data-timestamp="` +
			strconv.FormatInt(d.t.UnixMilli(), 10) + `"`
		if !hover {
			attrs += ` data-hover="false"`
		}
		return p.addToken(literal(`<span class="odate"` + attrs + ">" + d.text() + "</span>"))
	})
}

type date struct {
	t         time.Time
	timeOfDay bool // the value has a time, not only a day
	zoned     bool // the value has an offset of its own
}

func (d date) defaultFormat() string {
	switch {
	case d.zoned:
		return "%Y.%m.%d %H:%M %:z"
	case d.timeOfDay:
		return "%Y.%m.%d %H:%M"
	}
	return "%Y.%m.%d"
}

func (d date) text() string {
	switch {
	case d.zoned:
		return d.t.Format("2006.01.02 15:04 -07:00")
	case d.timeOfDay:
		return d.t.Format("2006.01.02 15:04")
	}
	return d.t.Format("2006.01.02")
}

func parseDate(v string) (date, bool) {
	if strings.EqualFold(v, "now") || v == "." {
		return date{t: time.Now().UTC().Truncate(time.Second), timeOfDay: true}, true
	}
	if n, err := strconv.ParseInt(v, 10, 64); err == nil {
		return date{t: time.Unix(n, 0).UTC(), timeOfDay: true}, true
	}
	for _, layout := range []string{"2006-01-02", "2006/01/02"} {
		if t, err := time.Parse(layout, v); err == nil {
			return date{t: t}, true
		}
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006/01/02T15:04:05"} {
		if t, err := time.Parse(layout, v); err == nil {
			return date{t: t, timeOfDay: true}, true
		}
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return date{t: t, timeOfDay: true, zoned: true}, true
	}
	return date{}, false
}

var offsetPattern = regexp.MustCompile(`^([+-])?([0-9]{1,2}):?([0-9]{2})?$`)

// "+08:00", "-5", "0800" or plain seconds
func parseOffset(v string) (int, bool) {
	if m := offsetPattern.FindStringSubmatch(v); m != nil {
		h, _ := strconv.Atoi(m[2])
		min := 0
		if m[3] != "" {
			min, _ = strconv.Atoi(m[3])
		}
		sec := h*3600 + min*60
		if m[1] == "-" {
			sec = -sec
		}
		return sec, true
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n, true
	}
	return 0, false
}
