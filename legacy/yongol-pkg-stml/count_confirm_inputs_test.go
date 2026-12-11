//ff:func feature=stml type=test control=iteration dimension=1
//ff:what countConfirmInputs — 요소 자신을 포함해 그 아래 data-confirm-input 개수를 세는지 본다
package stml

import "testing"

func TestCountConfirmInputs(t *testing.T) {
	in := func() *Element { return &Element{Tag: "input", ConfirmInput: true} }
	nested := &Element{Tag: "dialog", Children: []Child{{Element: in()}, {Element: &Element{Tag: "p", Children: []Child{{Element: in()}, {Element: &Element{Tag: "span"}}}}}}}
	cases := []struct {
		name string
		el   *Element
		want int
	}{
		{"none", &Element{Tag: "dialog", Children: []Child{{Element: &Element{Tag: "p"}}}}, 0},
		{"nested two", nested, 2},
		{"self", in(), 1},
	}
	for _, c := range cases {
		if got := countConfirmInputs(c.el); got != c.want {
			t.Errorf("%s: countConfirmInputs = %d, want %d", c.name, got, c.want)
		}
	}
}
