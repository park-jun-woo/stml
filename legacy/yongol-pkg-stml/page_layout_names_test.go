//ff:func feature=stml type=test control=iteration dimension=1
//ff:what pageLayoutNames — 뿌리 data-layout이 블록 data-layout보다 앞서고, 아무것도 정하지 않은 페이지는 빠진다
package stml

import "testing"

func TestPageLayoutNames(t *testing.T) {
	site, _ := ParseDir(writeSite(t, map[string]string{
		"a.html":           `<main></main>`,
		"b.html":           `<main data-layout="side"></main>`,
		"c.html":           `<main></main>`,
		"layouts/app.html": `<main><slot data-outlet></slot></main>`,
		"sitemap.html":     `<nav data-sitemap data-layout="app"><ul><li data-page="a">A</li><li data-page="b">B</li></ul></nav>`,
	}))
	got := pageLayoutNames(site)
	if len(got) != 2 || got[site.Page("a")] != "app" || got[site.Page("b")] != "side" {
		t.Errorf("got %v", got)
	}
}
