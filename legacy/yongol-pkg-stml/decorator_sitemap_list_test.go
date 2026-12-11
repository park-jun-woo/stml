//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.sitemapList — 사이트맵 <ul>의 <li>를 항목으로 읽고, <ul> 아닌 내용과 <ul> 안의 <li> 아닌 내용은 STP-009
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestSitemapList(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
		items      []string
	}{
		{"list", `<ul><li data-page="a">A</li><li data-page="b">B</li></ul>`, nil, []string{"a", "b"}},
		{"not a list", `text<ol></ol>`, []string{"STP-009@1:19", "STP-009@1:23"}, nil},
		{"not an entry", `<ul>x<span></span><li data-page="a">A</li></ul>`, []string{"STP-009@1:23", "STP-009@1:24"}, []string{"a"}},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap>`+c.body+`</nav>`))
		var got, items []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		for _, it := range sm.Navs[0].Items {
			items = append(items, it.Page.Name)
		}
		if !slices.Equal(got, c.want) || !slices.Equal(items, c.items) {
			t.Errorf("%s: diags %v, want %v; items %v", c.name, got, c.want, items)
		}
	}
}
