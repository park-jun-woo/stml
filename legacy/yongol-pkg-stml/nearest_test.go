//ff:func feature=stml type=test control=iteration dimension=1
//ff:what nearest — 조건을 만족하는 바깥 요소 중 가장 안쪽(목록의 뒤쪽) 것을 고르고 없으면 nil인지 본다
package stml

import "testing"

func TestNearest(t *testing.T) {
	isForm := func(e *Element) bool { return e.Tag == "form" }
	outer, inner := &Element{Tag: "form"}, &Element{Tag: "form"}
	cases := []struct {
		name string
		anc  []*Element
		want *Element
	}{
		{"empty", nil, nil},
		{"none match", []*Element{{Tag: "main"}}, nil},
		{"innermost wins", []*Element{{Tag: "main"}, outer, {Tag: "div"}, inner, {Tag: "p"}}, inner},
		{"only outer", []*Element{outer, {Tag: "div"}}, outer},
	}
	for _, c := range cases {
		if got := nearest(c.anc, isForm); got != c.want {
			t.Errorf("%s: nearest = %v, want %v", c.name, got, c.want)
		}
	}
}
