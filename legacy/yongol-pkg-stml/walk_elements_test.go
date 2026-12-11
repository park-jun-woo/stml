//ff:func feature=stml type=test control=sequence
//ff:what walkElements — 요소 트리를 문서 순서로 돌며 바깥 요소 목록(바깥부터)을 넘기고, 넘긴 목록이 뒤 방문에 덮이지 않는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestWalkElements(t *testing.T) {
	node := func(tag string, kids ...*Element) *Element {
		el := &Element{Tag: tag}
		for _, k := range kids {
			el.Children = append(el.Children, Child{Element: k}, Child{Text: "t"})
		}
		return el
	}
	tree := []*Element{node("main", node("a", node("a1", node("a1x")), node("a2")), node("b")), node("tail")}
	var lines []string
	var kept [][]*Element
	walkElements(tree, []*Element{{Tag: "outside"}}, func(el *Element, anc []*Element) {
		var path []string
		for _, a := range anc {
			path = append(path, a.Tag)
		}
		lines = append(lines, strings.Join(path, "/")+">"+el.Tag)
		kept = append(kept, anc)
	})
	want := "outside>main outside/main>a outside/main/a>a1 outside/main/a/a1>a1x outside/main/a>a2 outside/main>b outside>tail"
	if got := strings.Join(lines, " "); got != want {
		t.Errorf("walkElements order = %q, want %q", got, want)
	}
	if got := kept[2][len(kept[2])-1].Tag; got != "a" {
		t.Errorf("ancestors of a1 changed after the walk: last = %q, want a", got)
	}
	walkElements(nil, nil, func(*Element, []*Element) { t.Error("fn called for no elements") })
}
