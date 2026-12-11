//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isRadio — type="radio" 인 input 만 참(다른 type, type 없음, 다른 요소는 거짓)
package stml

import "testing"

func TestIsRadio(t *testing.T) {
	cases := []struct {
		el   *Element
		want bool
	}{
		{&Element{Tag: "input", Attrs: []Attr{{Name: "name", Value: "x"}, {Name: "type", Value: "radio"}}}, true},
		{&Element{Tag: "input", Attrs: []Attr{{Name: "type", Value: "checkbox"}}}, false},
		{&Element{Tag: "input"}, false},
		{&Element{Tag: "button", Attrs: []Attr{{Name: "type", Value: "radio"}}}, false},
	}
	for _, c := range cases {
		if got := isRadio(c.el); got != c.want {
			t.Errorf("isRadio(<%s %v>) = %v, want %v", c.el.Tag, c.el.Attrs, got, c.want)
		}
	}
}
