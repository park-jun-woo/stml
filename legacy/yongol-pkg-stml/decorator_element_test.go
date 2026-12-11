//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.element — 요소마다 바깥 범위(Scope)를 기록하고 속성을 읽은 뒤 자기 선언이 연 범위로 자식 요소에 내려간다(글 자식은 건너뜀)
package stml

import (
	"slices"
	"testing"
)

func TestElement(t *testing.T) {
	p, ds := ParsePage("p.html", []byte(`<main data-fetch="ListA">t<ul data-each="items"><li><span data-bind="name">x</span></li></ul></main>`))
	main := p.Elements[0]
	ul := main.Children[1].Element
	span := ul.Children[0].Element.Children[0].Element
	cases := []struct {
		name  string
		el    *Element
		fetch string
		each  []string
	}{
		{"root", main, "", nil},
		{"ul", ul, "ListA", nil},
		{"span", span, "ListA", []string{"items"}},
	}
	for _, c := range cases {
		if c.el.Scope.Fetch != c.fetch || !slices.Equal(c.el.Scope.Each, c.each) {
			t.Errorf("%s: scope %+v, want fetch %q each %v", c.name, c.el.Scope, c.fetch, c.each)
		}
	}
	if len(ds) != 0 || main.Fetch.Name != "ListA" || ul.Each.Name != "items" || span.Bind.Name != "name" {
		t.Errorf("attributes not read: diags %v", ds)
	}
}
