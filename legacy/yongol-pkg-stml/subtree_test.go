//ff:func feature=stml type=test control=iteration dimension=1
//ff:what subtree — 요소 자신과 그 아래 모든 요소를 문서 순서로 돌려주는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestSubtree(t *testing.T) {
	el := &Element{Tag: "form", Children: []Child{
		{Element: &Element{Tag: "label", Children: []Child{{Text: "Name"}, {Element: &Element{Tag: "input"}}}}},
		{Element: &Element{Tag: "button"}},
	}}
	var tags []string
	for _, e := range subtree(el) {
		tags = append(tags, e.Tag)
	}
	if got := strings.Join(tags, " "); got != "form label input button" {
		t.Errorf("subtree = %q, want %q", got, "form label input button")
	}
	if got := subtree(&Element{Tag: "br"}); len(got) != 1 || got[0].Tag != "br" {
		t.Errorf("leaf: subtree = %v, want [br]", got)
	}
}
