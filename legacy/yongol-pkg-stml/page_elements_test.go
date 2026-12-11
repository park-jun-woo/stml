//ff:func feature=stml type=test control=iteration dimension=1
//ff:what pageElements — 페이지의 모든 요소를 문서 순서(깊이 우선, 앞 형제 먼저)로 돌려주는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestPageElements(t *testing.T) {
	node := func(tag string, kids ...*Element) *Element {
		el := &Element{Tag: tag}
		for _, k := range kids {
			el.Children = append(el.Children, Child{Text: "t"}, Child{Element: k})
		}
		return el
	}
	p := &Page{Elements: []*Element{node("main", node("a", node("a1"), node("a2")), node("b")), node("extra")}}
	var tags []string
	for _, el := range pageElements(p) {
		tags = append(tags, el.Tag)
	}
	if got := strings.Join(tags, " "); got != "main a a1 a2 b extra" {
		t.Errorf("pageElements = %q, want %q", got, "main a a1 a2 b extra")
	}
	if got := pageElements(&Page{}); got != nil {
		t.Errorf("empty page: pageElements = %v, want nil", got)
	}
}
