//ff:func feature=stml type=test control=sequence
//ff:what crumbEdges — 항목 페이지에서 위쪽 페이지들로(그룹은 건너뛰고) 간선을 단다
package stml

import "testing"

func TestCrumbEdges(t *testing.T) {
	site, _ := ParseDir(writeSite(t, map[string]string{
		"list.html":   `<main></main>`,
		"detail.html": `<main></main>`,
		"other.html":  `<main></main>`,
		"sitemap.html": `<nav data-sitemap><ul><li>Group<ul>
<li data-page="list">List<ul><li data-page="detail" data-menu="false"></li></ul></li>
</ul></li><li data-page="other">Other</li></ul></nav>`,
	}))
	out := map[*Page][]*Page{}
	crumbEdges(site, site.Sitemap.Navs[0].Items, nil, out)
	if got := out[site.Page("detail")]; len(got) != 1 || got[0].Name != "list" {
		t.Errorf("detail: got %v", got)
	}
	if len(out[site.Page("list")]) != 0 || len(out[site.Page("other")]) != 0 {
		t.Errorf("top pages: want no edges, got %v", out)
	}
}
