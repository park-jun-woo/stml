//ff:func feature=stml type=test control=iteration dimension=1
//ff:what actionParts — action 요소 자신과 그 아래 요소를 문서 순서로 모으되 안쪽 다른 action 아래는 빼는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestActionParts(t *testing.T) {
	node := func(tag string, act bool, kids ...*Element) *Element {
		el := &Element{Tag: tag}
		if act {
			el.Action = &Ref{Name: tag}
		}
		for _, k := range kids {
			el.Children = append(el.Children, Child{Element: k})
		}
		return el
	}
	root := node("Outer", true,
		node("label", false, node("input", false)),
		node("Inner", true, node("inner-input", false, node("deeper", false))),
		node("button", false))
	cases := []struct {
		name string
		act  *Element
		want []string
	}{
		{"nested action kept, its content left out", root, []string{"Outer", "label", "input", "Inner", "button"}},
		{"lone action", node("Solo", true), []string{"Solo"}},
	}
	for _, c := range cases {
		var got []string
		for _, e := range actionParts(c.act) {
			got = append(got, e.Tag)
		}
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%s: actionParts = %v, want %v", c.name, got, c.want)
		}
	}
}
