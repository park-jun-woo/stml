//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.sitemapGroup — 하위 <ul>의 동적 메뉴 묶음 어휘를 읽어 묶음을 만들고, 읽힌 어휘가 하나도 없으면 nil(보통 목록)
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestSitemapGroup(t *testing.T) {
	cases := []struct {
		name, ul string
		want     []string
		ok       func(g *SitemapGroup) bool
	}{
		{"plain list", `<ul><li data-page="a">A</li></ul>`, nil, func(g *SitemapGroup) bool { return g == nil }},
		{"fetch", `<ul data-fetch="ListB"></ul>`, nil, func(g *SitemapGroup) bool { return g != nil && g.Pos.Col == 28 && g.Fetch.Name == "ListB" }},
		{"each", `<ul data-each="items"></ul>`, nil, func(g *SitemapGroup) bool { return g != nil && g.Each.Name == "items" }},
		{"link", `<ul data-link="b"></ul>`, nil, func(g *SitemapGroup) bool { return g != nil && g.Link.Name == "b" }},
		{"link params", `<ul data-link-params="item.id"></ul>`, nil, func(g *SitemapGroup) bool { return g != nil && len(g.LinkParams) == 1 }},
		{"label field", `<ul data-label-field="name"></ul>`, nil, func(g *SitemapGroup) bool { return g != nil && g.LabelField.Name == "name" }},
		{"nothing read", `<ul data-fetch="bad"></ul>`, []string{"STP-007@1:44"}, func(g *SitemapGroup) bool { return g == nil }},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap><ul><li>G`+c.ul+`</li></ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(sm.Navs[0].Items[0].Group) {
			t.Errorf("%s: diags %v, want %v; group %+v", c.name, got, c.want, sm.Navs[0].Items[0].Group)
		}
	}
}
