//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parseTree — 토큰으로 위치가 붙은 트리를 만들고(void·자기 닫힘·주석·CRLF·한글), 끝나지 않은 마크업·닫히지 않은 요소·짝 없는 끝 태그·문서형을 진단한다
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseTree(t *testing.T) {
	cases := []struct {
		src   string
		want  string // tree: tag@line:col(children), text "t"@line:col
		diags string
	}{
		{``, ``, ``},
		{"  \n\t", ``, ``},
		{`<main><h1>Title</h1></main>`, `main@1:1(h1@1:7("Title"@1:11))`, ``},
		{"<main>\r\n  <p>한글 <strong>x</strong></p>\r\n  <input data-field=a><br/><hr>\r\n</main>", `main@1:1(p@2:3("한글"@2:6 strong@2:13("x"@2:21)) input@3:3 br@3:23 hr@3:28)`, ``},
		{"<main>\n<!-- note -->\n<section/>x</main>", `main@1:1(section@3:1 "x"@3:11)`, ``},
		{"<main><!-- @override class=a --></main>", `main@1:1`, `STL-001@1:7`},
		{"<!DOCTYPE html>\n<main></main>", `main@2:1`, `STP-003@1:1`},
		{"text <main></main> tail", `"text"@1:1 main@1:6 "tail"@1:20`, ``},
		{"<main>\n  <p>a\n</main>", `main@1:1(p@2:3("a"@2:6))`, `STP-002@2:3`},
		{"<main><ul><li>", `main@1:1(ul@1:7(li@1:11))`, `STP-002@1:1;STP-002@1:7;STP-002@1:11`},
		{"<main></p></main>", `main@1:1`, `STP-002@1:7`},
		{"<main></main>\n<p", `main@1:1`, `STP-002@2:1`},
		{"<main>\n  <a href=\"x", `main@1:1`, `STP-002@2:3;STP-002@1:1`},
		{"<font>x</font>", `font@1:1("x"@1:7)`, `STP-003@1:1`},
		{"<p a=1 A=2></p>", `p@1:1`, `STP-008@1:8`},
	}
	var render func(ch []Child) string
	render = func(ch []Child) string {
		var out []string
		for _, c := range ch {
			if c.Element == nil {
				out = append(out, fmt.Sprintf("%q@%d:%d", c.Text, c.Pos.Line, c.Pos.Col))
				continue
			}
			s := fmt.Sprintf("%s@%d:%d", c.Element.Tag, c.Pos.Line, c.Pos.Col)
			if len(c.Element.Children) > 0 {
				s += "(" + render(c.Element.Children) + ")"
			}
			out = append(out, s)
		}
		return strings.Join(out, " ")
	}
	for _, c := range cases {
		top, ds := parseTree("p.html", []byte(c.src))
		var diags []string
		for _, d := range ds {
			diags = append(diags, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if g, d := render(top), strings.Join(diags, ";"); g != c.want || d != c.diags {
			t.Errorf("parseTree(%q) = %s [%s], want %s [%s]", c.src, g, d, c.want, c.diags)
		}
	}
}
