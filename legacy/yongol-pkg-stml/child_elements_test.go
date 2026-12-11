//ff:func feature=stml type=test control=sequence
//ff:what childElements — 글자 칸을 건너뛰고 자식 요소만 문서 순서로 돌려주는지 본다
package stml

import "testing"

func TestChildElements(t *testing.T) {
	a, b := &Element{Tag: "a"}, &Element{Tag: "b"}
	el := &Element{Children: []Child{{Text: "hi"}, {Element: a}, {Text: "mid"}, {Element: b}}}
	got := childElements(el)
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Errorf("childElements = %v, want [a b]", got)
	}
	if got := childElements(&Element{Children: []Child{{Text: "only text"}}}); got != nil {
		t.Errorf("childElements(text only) = %v, want nil", got)
	}
}
