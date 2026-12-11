//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.attrs — 이름은 소문자, 값은 엔티티 복호, 값 없음 표시, 이름·값 위치(여러 줄·한글), 중복은 둘째 이름 위치에 STP-008 하고 첫째만
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestTreeBuilderAttrs(t *testing.T) {
	cases := []struct {
		src   string // whole source; the start tag is src[off:]
		off   int
		want  string // name="value"@line:col/valueLine:valueCol, "!" when valueless
		diags string
	}{
		{`<main>`, 0, ``, ``},
		{`<a href="/x?a=1&amp;b=2" title='&lt;&#39;&gt;'>`, 0, `href="/x?a=1&b=2"@1:4/1:10 title="<'>"@1:26/1:33`, ``},
		{`<slot data-outlet>`, 0, `data-outlet!@1:7/1:7`, ``},
		{"<main>\n  <input\r\n    Data-Field=email Disabled>", 9, `data-field="email"@3:5/3:16 disabled!@3:22/3:22`, ``},
		{`<p data-이름="값" b>`, 0, `data-이름="값"@1:4/1:17 b!@1:22/1:22`, ``},
		{`<p title="a" TITLE="b" title=c>`, 0, `title="a"@1:4/1:11`, `STP-008@1:14 title is written twice; only the first is read;STP-008@1:24 title is written twice; only the first is read`},
		{`<p a=x a b=y>`, 0, `a="x"@1:4/1:6 b="y"@1:10/1:12`, `STP-008@1:8 a is written twice; only the first is read`},
		{`<p b="">`, 0, `b=""@1:4/1:7`, ``},
	}
	render := func(a Attr) string {
		v := fmt.Sprintf("=%q", a.Value)
		if a.Valueless {
			v = "!"
		}
		return fmt.Sprintf("%s%s@%d:%d/%d:%d", a.Name, v, a.Pos.Line, a.Pos.Col, a.ValuePos.Line, a.ValuePos.Col)
	}
	for _, c := range cases {
		src := []byte(c.src)
		b := &treeBuilder{file: "p.html", lines: lineStarts(src)}
		var got, diags []string
		for _, a := range b.attrs(src[c.off:], c.off) {
			got = append(got, render(a))
		}
		for _, d := range b.diags {
			diags = append(diags, fmt.Sprintf("%s@%d:%d %s", d.Code, d.Line, d.Col, d.Message))
		}
		if g, d := strings.Join(got, " "), strings.Join(diags, ";"); g != c.want || d != c.diags {
			t.Errorf("attrs(%q) = %s [%s], want %s [%s]", c.src, g, d, c.want, c.diags)
		}
	}
}
