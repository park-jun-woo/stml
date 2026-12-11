//ff:func feature=stml type=test control=iteration dimension=1
//ff:what attrOf — 적힌 속성을 이름으로 찾아 첫 것을 돌려주고 없으면 false인지 본다
package stml

import "testing"

func TestAttrOf(t *testing.T) {
	el := &Element{Attrs: []Attr{{Name: "class", Value: "a"}, {Name: "data-x", Value: "1"}, {Name: "data-x", Value: "2"}}}
	cases := []struct {
		name, attr, value string
		ok                bool
	}{
		{"first attribute", "class", "a", true},
		{"first of repeated", "data-x", "1", true},
		{"absent", "id", "", false},
	}
	for _, c := range cases {
		a, ok := attrOf(el, c.attr)
		if ok != c.ok || a.Value != c.value || (ok && a.Name != c.attr) {
			t.Errorf("%s: attrOf(%q) = %+v, %v; want value %q, %v", c.name, c.attr, a, ok, c.value, c.ok)
		}
	}
}
