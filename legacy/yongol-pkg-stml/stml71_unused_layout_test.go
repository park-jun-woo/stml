//ff:func feature=stml type=test control=sequence
//ff:what stml71UnusedLayout — 모든 페이지가 레이아웃을 정했을 때 아무도 안 쓰는 레이아웃을 파일 첫 칸에 보고, 정하지 않은 페이지가 있거나 페이지가 없으면 말하지 않음
package stml

import (
	"slices"
	"testing"
)

func TestStml71UnusedLayout(t *testing.T) {
	files := map[string]string{
		"a.html":            `<main data-layout="app"></main>`,
		"b.html":            `<main></main>`,
		"layouts/app.html":  `<main><slot data-outlet></slot></main>`,
		"layouts/side.html": `<main><slot data-outlet></slot></main>`,
		"layouts/old.html":  `<main><slot data-outlet></slot></main>`,
		"sitemap.html":      `<nav data-sitemap data-layout="side"><ul><li data-page="b">B</li></ul></nav>`,
	}
	site, diags := checkSite(t, files)
	got := stml71UnusedLayout(site)
	if len(got) != 1 || got[0].Message != `layout "old" is used by no page and no sitemap block` || got[0].Pos.Line != 1 || got[0].Pos.Col != 1 {
		t.Fatalf("got %+v", got)
	}
	if !slices.Contains(diags, "STL-010@1:1") {
		t.Errorf("Check does not report it: %v", diags)
	}
	files["c.html"] = `<main></main>`
	if site, _ := checkSite(t, files); stml71UnusedLayout(site) != nil {
		t.Error("a page naming no layout (defaultLayout): want nothing")
	}
	if site, _ := checkSite(t, map[string]string{"layouts/app.html": `<main><slot data-outlet></slot></main>`}); stml71UnusedLayout(site) != nil {
		t.Error("no pages: want nothing")
	}
}
