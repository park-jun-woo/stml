//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.open — 요소를 '<' 위치·속성과 함께 붙이고, void·자기 닫힘이 아니면 연다; 허용 안 된 태그는 STP-003(그래도 붙인다)
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestTreeBuilderOpen(t *testing.T) {
	cases := []struct {
		src         string // the start tag is src[off:]
		off         int
		tag         string
		selfClosing bool
		wantStack   string // open element tags after the call
		want        string // appended element "tag@line:col attr-names"
		diags       string
	}{
		{`<main data-route="/x">`, 0, "main", false, "outer main", "main@1:1 data-route", ""},
		{"<p>\n  <input data-field=a>", 6, "input", false, "outer", "input@2:3 data-field", ""},
		{`<br/>`, 0, "br", true, "outer", "br@1:1", ""},
		{`<section/>`, 0, "section", true, "outer", "section@1:1", ""},
		{`<template data-outcome=ok>`, 0, "template", false, "outer template", "template@1:1 data-outcome", ""},
		{`<font color=red>`, 0, "font", false, "outer font", "font@1:1 color", "STP-003@1:1 <font> is not an STML element"},
		{"한<svg/>", 3, "svg", true, "outer", "svg@1:4", "STP-003@1:4 <svg> is not an STML element"},
		{`<p a a>`, 0, "p", false, "outer p", "p@1:1 a", "STP-008@1:6 a is written twice; only the first is read"},
	}
	names := func(el *Element) string {
		var out []string
		for _, a := range el.Attrs {
			out = append(out, a.Name)
		}
		return strings.Join(out, " ")
	}
	for _, c := range cases {
		src := []byte(c.src)
		outer := &Element{Tag: "outer"}
		b := &treeBuilder{file: "p.html", lines: lineStarts(src), stack: []*Element{outer}}
		b.open(c.tag, src[c.off:], c.off, c.selfClosing)
		var stack, got, diags []string
		for _, el := range b.stack {
			stack = append(stack, el.Tag)
		}
		for _, ch := range outer.Children {
			got = append(got, strings.TrimSpace(fmt.Sprintf("%s@%d:%d %s", ch.Element.Tag, ch.Pos.Line, ch.Pos.Col, names(ch.Element))))
		}
		for _, d := range b.diags {
			diags = append(diags, fmt.Sprintf("%s@%d:%d %s", d.Code, d.Line, d.Col, d.Message))
		}
		if s, g, d := strings.Join(stack, " "), strings.Join(got, ";"), strings.Join(diags, ";"); s != c.wantStack || g != c.want || d != c.diags {
			t.Errorf("open(%q): stack %q, appended %q, diags %q; want %q, %q, %q", c.src, s, g, d, c.wantStack, c.want, c.diags)
		}
	}
}
