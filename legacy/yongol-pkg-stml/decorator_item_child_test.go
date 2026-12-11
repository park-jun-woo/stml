//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.itemChild — 사이트맵 <li> 내용: 글은 이름, 첫 <a href>는 외부 링크, 첫 <ul>은 하위 목록, 그 밖은 STP-009
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestItemChild(t *testing.T) {
	cases := []struct {
		name, li string
		want     []string
		ok       func(it *SitemapItem) bool
	}{
		{"label and one link", `<li>Docs <a href="https://x">X</a><a href="https://y">Y</a> more</li>`, []string{"STP-009@1:57"},
			func(it *SitemapItem) bool { return it.Label == "Docs more" && it.Href.Name == "https://x" }},
		{"one list", `<li>G<ul><li data-page="a">A</li></ul><ul></ul><span>s</span></li>`, []string{"STP-009@1:61", "STP-009@1:70"},
			func(it *SitemapItem) bool { return it.Label == "G" && len(it.Children) == 1 && it.Group == nil }},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap><ul>`+c.li+`</ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(sm.Navs[0].Items[0]) {
			t.Errorf("%s: diags %v, want %v; item %+v", c.name, got, c.want, sm.Navs[0].Items[0])
		}
	}
}
