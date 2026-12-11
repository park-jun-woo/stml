//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.itemLink — 사이트맵 <li>의 외부 <a href>: href를 링크로, 이름 없으면 링크 글을 이름으로; href 없음은 P10, 다른 속성은 foreign
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestItemLink(t *testing.T) {
	cases := []struct {
		name, li string
		want     []string
		ok       func(it *SitemapItem) bool
	}{
		{"href and title", `<li><a href="https://x" title="t">X <em>Y</em></a></li>`, []string{"STP-004@1:47"},
			func(it *SitemapItem) bool {
				return it.Href.Name == "https://x" && it.Href.Pos.Col == 36 && it.Label == "X Y"
			}},
		{"label kept", `<li>Lbl <a>X</a></li>`, []string{"STP-009@1:31"},
			func(it *SitemapItem) bool { return it.Href == nil && it.Label == "Lbl" }},
		{"empty href", `<li><a href="">X</a></li>`, []string{"STP-009@1:27", "STP-007@1:30"},
			func(it *SitemapItem) bool { return it.Href == nil && it.Label == "X" }},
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
