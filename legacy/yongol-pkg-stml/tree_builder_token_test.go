//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.token — 토큰 종류별로 연다(시작·자기 닫힘), 닫는다, 글자를 붙인다, 주석을 본다, 문서형은 STP-003
package stml

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestTreeBuilderToken(t *testing.T) {
	cases := []struct {
		src   string // one token
		tt    html.TokenType
		want  string // "top-level content | open tags" after the token
		diags string
	}{
		{`<main>`, html.StartTagToken, "main | main", ""},
		{`<section/>`, html.SelfClosingTagToken, "section |", ""},
		{`</p>`, html.EndTagToken, "|", "STP-002@1:1"},
		{`  a &lt; b `, html.TextToken, "a < b@1:3 |", ""},
		{`<!-- @override class=x -->`, html.CommentToken, "|", "STL-001@1:1"},
		{`<!-- note -->`, html.CommentToken, "|", ""},
		{`<!DOCTYPE html>`, html.DoctypeToken, "|", "STP-003@1:1"},
	}
	render := func(b *treeBuilder) (string, string) {
		var top, stack, diags []string
		for _, ch := range b.top {
			if ch.Element != nil {
				top = append(top, ch.Element.Tag)
				continue
			}
			top = append(top, fmt.Sprintf("%s@%d:%d", ch.Text, ch.Pos.Line, ch.Pos.Col))
		}
		for _, el := range b.stack {
			stack = append(stack, el.Tag)
		}
		for _, d := range b.diags {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		return strings.TrimSpace(strings.Join(top, " ") + " | " + strings.Join(stack, " ")), strings.Join(diags, ";")
	}
	for _, c := range cases {
		src := []byte(c.src)
		z := html.NewTokenizer(bytes.NewReader(src))
		tt := z.Next()
		b := &treeBuilder{file: "p.html", lines: lineStarts(src)}
		b.token(tt, z.Token(), src, 0)
		if got, diags := render(b); tt != c.tt || got != c.want || diags != c.diags {
			t.Errorf("token(%q) [%v] = %q [%s], want %q [%s]", c.src, tt, got, diags, c.want, c.diags)
		}
	}
}
