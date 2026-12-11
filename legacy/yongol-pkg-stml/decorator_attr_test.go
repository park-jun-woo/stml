//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.attr — 속성 하나를 허용 HTML(값 검사)·data-param-*(페이지)·파일 종류의 어휘로 읽고, 아니면 P06(다른 파일 어휘)·P05(모르는 data-*)·P04(HTML)
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestAttr(t *testing.T) {
	cases := []struct {
		name, src string
		layout    bool
		want      []string
		ok        func(e *Element) bool
	}{
		{"html for every element", `<main title="t">x</main>`, false, nil, func(e *Element) bool { return e.Attrs[0].Name == "title" }},
		{"html for the tag", `<input type="date">`, false, nil, func(e *Element) bool { return e.Tag == "input" }},
		{"param on a page", `<main data-param-id="route.Id">x</main>`, false, nil, func(e *Element) bool { return len(e.Params) == 1 }},
		{"page vocabulary", `<main data-fetch="ListA">x</main>`, false, nil, func(e *Element) bool { return e.Fetch.Name == "ListA" }},
		{"shared vocabulary in a layout", `<main data-link="home">x</main>`, true, nil, func(e *Element) bool { return e.Link.Name == "home" }},
		{"page vocabulary in a layout", `<main data-fetch="ListA">x</main>`, true, []string{"STP-006@1:7"}, func(e *Element) bool { return e.Fetch == nil }},
		{"layout vocabulary in a page", `<main data-outlet>x</main>`, false, []string{"STP-006@1:7"}, func(e *Element) bool { return !e.Outlet }},
		{"param in a layout", `<main data-param-id="route.Id">x</main>`, true, []string{"STP-006@1:7"}, func(e *Element) bool { return e.Params == nil }},
		{"unknown data", `<main data-foo="1">x</main>`, false, []string{"STP-005@1:7"}, func(e *Element) bool { return true }},
		{"other html", `<main style="x">x</main>`, false, []string{"STP-004@1:7"}, func(e *Element) bool { return true }},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(c.src))
		els := p.Elements
		if c.layout {
			l, lds := ParseLayout("app.html", []byte(c.src))
			els, ds = l.Elements, lds
		}
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(els[0]) {
			t.Errorf("%s: diags %v, want %v; model ok=%v", c.name, got, c.want, c.ok(els[0]))
		}
	}
}
