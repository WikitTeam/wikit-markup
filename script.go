package wikitm

import (
	_ "embed"
	"strconv"
)

// Script is the browser side, defines window.WIKITM. Put it in <head> on
// every page with rendered output. Not async/defer, footnote clicks break
// if it loads late.
//
//go:embed script/wikitm.js
var Script string

// FrameScript goes at the top of an [[html]] frame's document and reports
// its height to Script. Return it from HTMLBlocks.InjectedCode, and put it
// in the served file for external="true" too.
func FrameScript(id string) string {
	return `<script>(function(){function send(){parent.postMessage({wikitmFrame:` + strconv.Quote(id) +
		`,height:document.documentElement.scrollHeight},"*")}` +
		`addEventListener("load",send);new ResizeObserver(send).observe(document.documentElement)})()</script>`
}
