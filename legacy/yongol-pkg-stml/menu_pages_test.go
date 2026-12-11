//ff:func feature=stml type=test control=iteration dimension=1
//ff:what menuPages — 메뉴가 그리는 있는 페이지만(필수 마디 페이지·숨긴 페이지·없는 페이지 제외), 사이트맵 없으면 nil
package stml

import "testing"

func TestMenuPages(t *testing.T) {
	site, _ := ParseDir(writeSite(t, map[string]string{
		"home.html": `<main></main>`,
		"unit.html": `<main data-route="/units/:id"></main>`,
		"note.html": `<main></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="home">Home</li>
<li data-page="unit">Unit</li>
<li data-page="note" data-menu="false">Note</li>
<li data-page="ghost">Ghost</li>
</ul></nav>`,
	}))
	got := menuPages(site)
	if len(got) != 1 || got[0].Name != "home" {
		t.Errorf("got %v", got)
	}
	if menuPages(&Site{}) != nil {
		t.Error("no sitemap: want nil")
	}
}
