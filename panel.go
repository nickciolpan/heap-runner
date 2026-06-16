//go:build js && wasm

package main

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	kwRe   = regexp.MustCompile(`\b(go|func|chan|select|for|range|if|else|return|var|type|struct|defer|case|switch|default|package|import|nil|make)\b`)
	typeRe = regexp.MustCompile(`\b(int|string|bool|sync|Mutex|WaitGroup|Counter|runtime)\b`)
)

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

// highlight applies very light, line-aware syntax coloring. Comments are split
// off first so keywords inside them are not colored.
func highlight(code string) string {
	lines := strings.Split(htmlEscape(code), "\n")
	for i, ln := range lines {
		body, comment := ln, ""
		if idx := strings.Index(ln, "//"); idx >= 0 {
			body, comment = ln[:idx], ln[idx:]
		}
		body = kwRe.ReplaceAllString(body, `<span class="kw">$1</span>`)
		body = typeRe.ReplaceAllString(body, `<span class="ty">$1</span>`)
		if comment != "" {
			comment = `<span class="com">` + comment + `</span>`
		}
		lines[i] = body + comment
	}
	return strings.Join(lines, "\n")
}

// pillSelect renders the one editable token as a <select>; its onchange calls a
// global JS shim that forwards into the Go runtime.
func pillSelect(r *room) string {
	if len(r.pills) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<select class="pill" onchange="golearnPill(this.selectedIndex)">`)
	for i, opt := range r.pills {
		sel := ""
		if i == r.pillIdx {
			sel = " selected"
		}
		b.WriteString("<option" + sel + ">" + htmlEscape(opt) + "</option>")
	}
	b.WriteString("</select>")
	return b.String()
}

func (g *game) buildPanel(r *room, won bool) string {
	hl := highlight(r.code(r))
	hl = strings.ReplaceAll(hl, "«PILL»", pillSelect(r))

	wantClass := "want"
	wantMark := ""
	if won {
		wantClass = "want ok"
		wantMark = "   ✓ green"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="pname">LEVEL %d — %s</div>`, r.level, htmlEscape(r.name))
	fmt.Fprintf(&b, `<div class="plesson">%s</div>`, htmlEscape(r.lesson))
	fmt.Fprintf(&b, `<pre class="code">%s</pre>`, hl)
	fmt.Fprintf(&b, `<div class="%s">%s%s</div>`, wantClass, htmlEscape(r.want), wantMark)
	b.WriteString(`<div class="legend">Click the amber <b>pill</b> to swap that token — the binary genuinely runs your choice, and the canvas obeys it.</div>`)
	return b.String()
}

func (g *game) syncPanel() {
	if !g.panel.Truthy() {
		return
	}
	r := g.room()
	won := r.won != nil && r.won(g, r)
	key := fmt.Sprintf("%d:%d:%v", g.cur, r.pillIdx, won)
	if key == g.panelKey {
		return
	}
	g.panelKey = key
	g.panel.Set("innerHTML", g.buildPanel(r, won))
}
