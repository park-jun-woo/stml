//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isFieldHost — input·select·textarea·fieldset 과 아일랜드만 data-field를 받는다
package stml

import "testing"

func TestIsFieldHost(t *testing.T) {
	cases := []struct {
		el   *Element
		want bool
	}{
		{&Element{Tag: "input"}, true},
		{&Element{Tag: "select"}, true},
		{&Element{Tag: "textarea"}, true},
		{&Element{Tag: "fieldset"}, true},
		{&Element{Tag: "div", Component: &Ref{Name: "MapPicker"}}, true},
		{&Element{Tag: "div"}, false},
		{&Element{Tag: "button"}, false},
	}
	for _, c := range cases {
		if got := isFieldHost(c.el); got != c.want {
			t.Errorf("isFieldHost(<%s component=%v>) = %v, want %v", c.el.Tag, c.el.Component != nil, got, c.want)
		}
	}
}
