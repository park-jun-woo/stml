//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.sitemapItem — 사이트맵 <li> 하나를 위치·속성(원문 보존)·이름·하위 목록과 함께 읽고 data-menu 없으면 메뉴에 보인다
package stml

import (
	"testing"
)

func TestSitemapItem(t *testing.T) {
	cases := []struct {
		name, li string
		ok       func(it *SitemapItem) bool
	}{
		{"bare", `<li></li>`, func(it *SitemapItem) bool { return it.Pos.Col == 23 && it.Menu && it.Attrs == nil && it.Label == "" }},
		{"page with children", `<li data-page="a" data-icon="home">A<ul><li data-page="b">B</li></ul></li>`,
			func(it *SitemapItem) bool {
				return it.Page.Name == "a" && it.Icon.Name == "home" && len(it.Attrs) == 2 && it.Label == "A" && it.Children[0].Page.Name == "b" && it.Menu
			}},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap><ul>`+c.li+`</ul></nav>`))
		if len(ds) != 0 || !c.ok(sm.Navs[0].Items[0]) {
			t.Errorf("%s: diags %v; item %+v", c.name, ds, sm.Navs[0].Items[0])
		}
	}
}
