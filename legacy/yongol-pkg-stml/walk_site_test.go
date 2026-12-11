//ff:func feature=stml type=test control=iteration dimension=1
//ff:what walkSite — 페이지 요소를 파일·문서 순서로 페이지와 함께, 이어서 레이아웃 요소를 페이지 없이 방문하는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestWalkSite(t *testing.T) {
	node := func(tag string, kids ...*Element) *Element {
		el := &Element{Tag: tag}
		for _, k := range kids {
			el.Children = append(el.Children, Child{Element: k})
		}
		return el
	}
	site := &Site{
		Pages:   []*Page{{Name: "p1", Elements: []*Element{node("main", node("form"))}}, {Name: "p2", Elements: []*Element{node("article")}}},
		Layouts: []*Layout{{Name: "app", Elements: []*Element{node("body", node("slot"))}}},
	}
	var got []string
	for _, v := range walkSite(site) {
		page := "-"
		if v.Page != nil {
			page = v.Page.Name
		}
		got = append(got, page+":"+v.El.Tag+":"+strings.Repeat("^", len(v.Anc)))
	}
	want := "p1:main: p1:form:^ p2:article: -:body: -:slot:^"
	if s := strings.Join(got, " "); s != want {
		t.Errorf("walkSite = %q, want %q", s, want)
	}
	if got := walkSite(&Site{}); got != nil {
		t.Errorf("empty site: walkSite = %v, want nil", got)
	}
}
