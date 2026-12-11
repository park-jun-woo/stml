//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.sitemapNav — 사이트맵 최상위 항목: <nav data-sitemap>만 블록으로 읽고(속성·<ul> 목록) 글·다른 요소·표시 없는 <nav>는 STP-009
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestSitemapNav(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
		navs      int
	}{
		{"text", `hello`, []string{"STP-009@0:0", "STP-009@1:1"}, 0},
		{"other element", `<section></section>`, []string{"STP-009@0:0", "STP-009@1:1"}, 0},
		{"nav without data-sitemap", `<nav></nav>`, []string{"STP-009@0:0", "STP-009@1:1"}, 0},
		{"block", `<nav data-sitemap data-layout="app"><ul><li data-page="a">A</li></ul><ul><li data-page="b">B</li></ul></nav>`, nil, 1},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(c.src))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || len(sm.Navs) != c.navs {
			t.Errorf("%s: diags %v, want %v; navs %d", c.name, got, c.want, len(sm.Navs))
		}
	}
	sm, _ := ParseSitemap("sitemap.html", []byte(`<p></p><nav data-sitemap data-layout="app"><ul><li data-page="a">A</li></ul><ul><li data-page="b">B</li></ul></nav>`))
	if nav := sm.Navs[0]; nav.Pos.Col != 8 || nav.Layout.Name != "app" || len(nav.Items) != 2 || nav.Items[1].Page.Name != "b" {
		t.Errorf("block read as %+v", nav)
	}
}
