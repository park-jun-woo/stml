//ff:func feature=stml type=test control=iteration dimension=1
//ff:what pageSources — 페이지 모든 요소의 값 원천을 문서 순서로 이어 붙이는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestPageSources(t *testing.T) {
	src := func(name string) Source { return Source{Kind: SourceQuery, Name: name} }
	child := &Element{LinkParams: []Binding{{From: src("c")}}, State: &Guard{Expr: &GuardExpr{Kind: GuardTruthy, Ref: src("d")}}}
	root := &Element{Params: []Param{{Source: src("a")}, {Source: src("b")}}, Children: []Child{{Element: &Element{}}, {Element: child}}}
	var names []string
	for _, s := range pageSources(&Page{Elements: []*Element{root, {Props: []Binding{{From: src("e")}}}}}) {
		names = append(names, s.Name)
	}
	if got := strings.Join(names, " "); got != "a b c d e" {
		t.Errorf("pageSources = %q, want %q", got, "a b c d e")
	}
	if got := pageSources(&Page{Elements: []*Element{{}}}); got != nil {
		t.Errorf("no sources: pageSources = %v, want nil", got)
	}
}
