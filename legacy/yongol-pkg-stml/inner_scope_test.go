//ff:func feature=stml type=test control=iteration dimension=1
//ff:what innerScope — data-fetch·data-options는 새 원천(each 초기화), data-each는 배열로 내려가고, data-action은 요청 본문(group 초기화), fieldset data-field는 하위 묶음을 연다
package stml

import (
	"slices"
	"testing"
)

func TestInnerScope(t *testing.T) {
	outer := Scope{Fetch: "ListA", Each: []string{"items"}, Action: "CreateA", Group: []string{"owner"}}
	r := func(n string) *Ref { return &Ref{Name: n} }
	cases := []struct {
		name string
		el   *Element
		want Scope
	}{
		{"nothing", &Element{Tag: "p"}, outer},
		{"fetch", &Element{Tag: "section", Fetch: r("ListB")}, Scope{Fetch: "ListB", Action: "CreateA", Group: []string{"owner"}}},
		{"options", &Element{Tag: "select", Options: r("ListC")}, Scope{Fetch: "ListC", Action: "CreateA", Group: []string{"owner"}}},
		{"fetch and each", &Element{Tag: "ul", Fetch: r("ListB"), Each: r("rows")}, Scope{Fetch: "ListB", Each: []string{"rows"}, Action: "CreateA", Group: []string{"owner"}}},
		{"each", &Element{Tag: "li", Each: r("tags")}, Scope{Fetch: "ListA", Each: []string{"items", "tags"}, Action: "CreateA", Group: []string{"owner"}}},
		{"action", &Element{Tag: "form", Action: r("UpdateA")}, Scope{Fetch: "ListA", Each: []string{"items"}, Action: "UpdateA"}},
		{"fieldset field", &Element{Tag: "fieldset", Field: r("address")}, Scope{Fetch: "ListA", Each: []string{"items"}, Action: "CreateA", Group: []string{"owner", "address"}}},
		{"input field", &Element{Tag: "input", Field: r("name")}, outer},
	}
	for _, c := range cases {
		got := innerScope(c.el, outer)
		if got.Fetch != c.want.Fetch || got.Action != c.want.Action || !slices.Equal(got.Each, c.want.Each) || !slices.Equal(got.Group, c.want.Group) {
			t.Errorf("%s: scope %+v, want %+v", c.name, got, c.want)
		}
	}
	if !slices.Equal(outer.Each, []string{"items"}) || !slices.Equal(outer.Group, []string{"owner"}) {
		t.Errorf("outer scope changed: %+v", outer)
	}
}
