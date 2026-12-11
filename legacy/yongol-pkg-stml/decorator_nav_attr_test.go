//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.navAttr — 사이트맵 <nav>의 data-sitemap(값 없음)·data-layout·data-entry·data-access를 읽고 그 밖은 foreign으로 보고
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestNavAttr(t *testing.T) {
	cases := []struct {
		name, attrs string
		want        []string
		ok          func(n *SitemapNav) bool
	}{
		{"every attribute", `data-sitemap data-layout="app" data-entry data-access="guest"`, nil,
			func(n *SitemapNav) bool {
				return n.Layout.Name == "app" && n.Layout.Pos.Col == 32 && n.Entry && n.Access.Kind == "guest"
			}},
		{"valued marker and foreign", `data-sitemap="x" data-page="a"`, []string{"STP-007@1:20", "STP-006@1:23"},
			func(n *SitemapNav) bool { return n.Layout == nil && !n.Entry && n.Access == nil }},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav `+c.attrs+`><ul><li data-page="a">A</li></ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(sm.Navs[0]) {
			t.Errorf("%s: diags %v, want %v; nav %+v", c.name, got, c.want, sm.Navs[0])
		}
	}
}
