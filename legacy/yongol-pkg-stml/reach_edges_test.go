//ff:func feature=stml type=test control=sequence
//ff:what reachEdges — 페이지 요소의 이동과 빵부스러기 윗단계가 간선이고, 레이아웃의 이동은 간선이 아니다
package stml

import "testing"

func TestReachEdges(t *testing.T) {
	site, _ := ParseDir(writeSite(t, map[string]string{
		"home.html":        `<main><a data-link="list">L</a></main>`,
		"list.html":        `<main></main>`,
		"detail.html":      `<main></main>`,
		"layouts/app.html": `<main><a data-link="detail">D</a><slot data-outlet></slot></main>`,
		"sitemap.html":     `<nav data-sitemap><ul><li data-page="list">List<ul><li data-page="detail" data-menu="false"></li></ul></li></ul></nav>`,
	}))
	got := reachEdges(site)
	if e := got[site.Page("home")]; len(e) != 1 || e[0].Name != "list" {
		t.Errorf("home: got %v", e)
	}
	if e := got[site.Page("detail")]; len(e) != 1 || e[0].Name != "list" {
		t.Errorf("detail: got %v", e)
	}
	if len(got[site.Page("list")]) != 0 {
		t.Errorf("list: layout links are no page's edges, got %v", got[site.Page("list")])
	}
}
