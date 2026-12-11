//ff:func feature=stml type=test control=sequence
//ff:what pageActions — 모든 페이지의 data-action 요소를 페이지·바깥 요소와 함께 돌려주고 레이아웃의 action과 일반 요소는 빼는지 본다
package stml

import "testing"

func TestPageActions(t *testing.T) {
	act := func(name string, kids ...*Element) *Element {
		el := &Element{Tag: "form", Action: &Ref{Name: name}}
		for _, k := range kids {
			el.Children = append(el.Children, Child{Element: k})
		}
		return el
	}
	a1 := act("A1", &Element{Tag: "input"})
	root1 := &Element{Tag: "main", Children: []Child{{Element: a1}}}
	a2 := act("A2")
	p1 := &Page{Name: "p1", Elements: []*Element{root1}}
	p2 := &Page{Name: "p2", Elements: []*Element{a2}}
	site := &Site{
		Pages:   []*Page{p1, p2},
		Layouts: []*Layout{{Name: "l", Elements: []*Element{act("LayoutLogout")}}},
	}
	got := pageActions(site)
	if len(got) != 2 {
		t.Fatalf("pageActions = %v, want 2 visits", got)
	}
	if got[0].El != a1 || got[0].Page != p1 || len(got[0].Anc) != 1 || got[0].Anc[0] != root1 {
		t.Errorf("[0] = %+v, want A1 on p1 under main", got[0])
	}
	if got[1].El != a2 || got[1].Page != p2 || len(got[1].Anc) != 0 {
		t.Errorf("[1] = %+v, want A2 at the root of p2", got[1])
	}
	if got := pageActions(&Site{}); got != nil {
		t.Errorf("empty site: pageActions = %v, want nil", got)
	}
}
