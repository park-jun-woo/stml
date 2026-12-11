//ff:func feature=stml type=test control=iteration dimension=1
//ff:what hasAncestor — 바깥 요소 중 하나라도 조건을 만족하면 참, 없거나 비면 거짓인지 본다
package stml

import "testing"

func TestHasAncestor(t *testing.T) {
	isForm := func(e *Element) bool { return e.Tag == "form" }
	cases := []struct {
		name string
		anc  []*Element
		want bool
	}{
		{"empty", nil, false},
		{"none match", []*Element{{Tag: "main"}, {Tag: "div"}}, false},
		{"outer matches", []*Element{{Tag: "form"}, {Tag: "div"}}, true},
	}
	for _, c := range cases {
		if got := hasAncestor(c.anc, isForm); got != c.want {
			t.Errorf("%s: hasAncestor = %v, want %v", c.name, got, c.want)
		}
	}
}
