//ff:func feature=stml type=test control=iteration dimension=1
//ff:what bindingAttr — 매핑 속성(data-link-params 등)을 읽어 Binding 목록으로 저장하고 나쁜 항목은 제자리 진단으로 뺀다
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestBindingAttr(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
		ok        func(e *Element) bool
	}{
		{"elided and arrow forms", `<main data-link-params="item.id, route.Id -> id">x</main>`, nil,
			func(e *Element) bool {
				return len(e.LinkParams) == 2 && e.LinkParams[0].From.Kind == SourceItem && e.LinkParams[0].To.Name == "" && e.LinkParams[1].To.Name == "id" && e.LinkParams[1].To.Pos.Col == 46
			}},
		{"bad item left out", `<main data-link-params="item.id, x">x</main>`, []string{"STP-007@1:34"},
			func(e *Element) bool { return len(e.LinkParams) == 1 && e.LinkParams[0].From.Name == "id" }},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(c.src))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(p.Elements[0]) {
			t.Errorf("%s: diags %v, want %v; model ok=%v", c.name, got, c.want, c.ok(p.Elements[0]))
		}
	}
}
