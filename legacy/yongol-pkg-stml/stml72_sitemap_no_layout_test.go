//ff:func feature=stml type=test control=sequence
//ff:what stml72SitemapNoLayout — 메뉴가 페이지를 그리는데 레이아웃이 없으면 첫 블록에 보고, 레이아웃 파일·이름·그릴 페이지가 있으면 말하지 않음
package stml

import (
	"slices"
	"testing"
)

func TestStml72SitemapNoLayout(t *testing.T) {
	files := map[string]string{
		"home.html":    `<main></main>`,
		"sitemap.html": `<nav data-sitemap><ul><li data-page="home">Home</li></ul></nav>`,
	}
	site, diags := checkSite(t, files)
	got := stml72SitemapNoLayout(site)
	if len(got) != 1 || got[0].Message != "the sitemap menu draws 1 page(s) but the site has no layout to show it in" || got[0].Pos.Line != 1 {
		t.Fatalf("got %+v", got)
	}
	if !slices.Contains(diags, "STL-011@1:1") {
		t.Errorf("Check does not report it: %v", diags)
	}
	hidden := map[string]string{
		"home.html":    `<main></main>`,
		"sitemap.html": `<nav data-sitemap><ul><li data-page="home" data-menu="false">Home</li></ul></nav>`,
	}
	named := map[string]string{
		"home.html":    `<main data-layout="app"></main>`,
		"sitemap.html": `<nav data-sitemap><ul><li data-page="home">Home</li></ul></nav>`,
	}
	withFile := map[string]string{
		"home.html":        `<main></main>`,
		"layouts/app.html": `<main><slot data-outlet></slot></main>`,
		"sitemap.html":     `<nav data-sitemap><ul><li data-page="home">Home</li></ul></nav>`,
	}
	for name, fs := range map[string]map[string]string{"hidden": hidden, "withFile": withFile} {
		if site, _ := checkSite(t, fs); stml72SitemapNoLayout(site) != nil {
			t.Errorf("%s: want nothing", name)
		}
	}
	// A page naming a missing layout is STV-034, not this rule.
	site, _ = ParseDir(writeSite(t, named))
	if stml72SitemapNoLayout(site) != nil {
		t.Error("named: want nothing")
	}
	if stml72SitemapNoLayout(&Site{}) != nil {
		t.Error("no sitemap: want nothing")
	}
}
