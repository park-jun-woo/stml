//ff:func feature=stml type=test control=iteration dimension=1
//ff:what hasAttr — 그 이름의 속성이 적혀 있으면 참(값 없음도), 대소문자는 정확히 비교
package stml

import "testing"

func TestHasAttr(t *testing.T) {
	el := &Element{Tag: "nav", Attrs: []Attr{{Name: "data-sitemap", Valueless: true}, {Name: "data-layout", Value: "main"}}}
	cases := []struct {
		el   *Element
		name string
		want bool
	}{
		{el, "data-sitemap", true},
		{el, "data-layout", true},
		{el, "data-access", false},
		{el, "DATA-SITEMAP", false},
		{&Element{Tag: "nav"}, "data-sitemap", false},
	}
	for _, c := range cases {
		if got := hasAttr(c.el, c.name); got != c.want {
			t.Errorf("hasAttr(%v, %q) = %v, want %v", c.el.Attrs, c.name, got, c.want)
		}
	}
}
