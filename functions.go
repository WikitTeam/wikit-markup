package wikitm

import (
	"regexp"
	"strings"
)

// [[#expr]], [[#if]], [[#ifexpr]]. They end at the first ]] so no nesting.
// Run early so you can do [[div class="box [[#if 1 | wide | narrow ]]"]].
var (
	exprTag   = regexp.MustCompile(`(?is)\[\[#(expr)\s(.*?)\]\]`)
	ifTag     = regexp.MustCompile(`(?is)\[\[#(if)\s(.*?)\]\]`)
	ifexprTag = regexp.MustCompile(`(?is)\[\[#(ifexpr)\s(.*?)\]\]`)
)

// functionsRule pastes the results back into the source as plain text.
//
// separator is " | " with the spaces, [[#if 0|a|b]] tests "0|a|b" (true).
// no trim either
//
// Tags match any case but only lowercase does anything, [[#IF 1 | a ]] is
// empty.
//
// Messages show them raw. Can't just skip the rule there, the [link] rule
// would grab "[[#if 1 | a ]]" and make "[<a href="#if">1 | a</a> ]".
func functionsRule(p *parser) {
	p.src = exprTag.ReplaceAllStringFunc(p.src, func(m string) string {
		if p.opts.Context == MessageContext {
			return p.addToken(literal(escaper.Replace(m)))
		}
		g := exprTag.FindStringSubmatch(m)
		if g[1] != "expr" {
			return ""
		}
		return evalExpr(g[2])
	})
	p.src = ifexprTag.ReplaceAllStringFunc(p.src, func(m string) string {
		if p.opts.Context == MessageContext {
			return p.addToken(literal(escaper.Replace(m)))
		}
		g := ifexprTag.FindStringSubmatch(m)
		if g[1] != "ifexpr" {
			return ""
		}
		cond, then, els := ifParts(g[2])
		if p.collect {
			return then + "\n" + els
		}
		v, err := exprValueOf(cond)
		switch {
		case err != "":
			return string(err)
		case v.truthy():
			return then
		}
		return els
	})
	p.src = ifTag.ReplaceAllStringFunc(p.src, func(m string) string {
		if p.opts.Context == MessageContext {
			return p.addToken(literal(escaper.Replace(m)))
		}
		g := ifTag.FindStringSubmatch(m)
		if g[1] != "if" {
			return ""
		}
		cond, then, els := ifParts(g[2])
		if p.collect {
			return then + "\n" + els
		}
		if cond == "" || cond == "0" || cond == "false" {
			return els
		}
		return then
	})
}

func ifParts(s string) (cond, then, els string) {
	parts := strings.SplitN(s, " | ", 3)
	cond = parts[0]
	if len(parts) > 1 {
		then = phpTrim(parts[1])
	}
	if len(parts) > 2 {
		els = phpTrim(parts[2])
	}
	return cond, then, els
}
