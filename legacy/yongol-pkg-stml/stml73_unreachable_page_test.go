//ff:func feature=stml type=test control=sequence
//ff:what stml73UnreachablePage — 색인이 있을 때 닿지 않는 페이지를 뿌리 요소에 보고, 링크로 닿거나 색인이 없으면 말하지 않음
package stml

import (
	"slices"
	"testing"
)

func TestStml73UnreachablePage(t *testing.T) {
	files := map[string]string{
		"home.html":        `<main><a data-link="detail">D</a></main>`,
		"detail.html":      `<main></main>`,
		"orphan.html":      "\n<main></main>",
		"layouts/app.html": `<main><slot data-outlet></slot></main>`,
		"sitemap.html":     `<nav data-sitemap data-layout="app"><ul><li data-page="home" data-index>Home</li><li data-page="detail" data-menu="false"></li></ul></nav>`,
	}
	site, diags := checkSite(t, files)
	got := stml73UnreachablePage(site)
	if len(got) != 1 || got[0].Message != `page "orphan" is reached from no menu entry, index, entry block or link` || got[0].Pos.Line != 2 {
		t.Fatalf("got %+v", got)
	}
	if !slices.Contains(diags, "STL-012@2:1") {
		t.Errorf("Check does not report it: %v", diags)
	}
	files["sitemap.html"] = `<nav data-sitemap data-layout="app"><ul><li data-page="home">Home</li><li data-page="detail" data-menu="false"></li></ul></nav>`
	if site, _ := checkSite(t, files); stml73UnreachablePage(site) != nil {
		t.Error("no data-index (manifest frontend.index): want nothing")
	}
}
