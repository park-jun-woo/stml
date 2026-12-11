//ff:func feature=stml type=test control=iteration dimension=1
//ff:what paramMappings — 페이지·레이아웃 data-link, 페이지 이름 data-redirect, 사이트맵 동적 그룹 링크 중 대상이 있는 것만 짝 목록으로 모은다
package stml

import (
	"fmt"
	"strings"
	"testing"
)

func TestParamMappings(t *testing.T) {
	files := map[string]string{
		"home.html": `<main data-route="/home/:id">
<a data-link="unit" data-link-params="route.id">U</a>
<a data-link="ghost">G</a>
<form data-action="Save" data-redirect="unit" data-redirect-params="id"><button type="submit">s</button></form>
<form data-action="Go" data-redirect="/home/1"><button type="submit">s</button></form>
<form data-action="Lost" data-redirect="ghost"><button type="submit">s</button></form>
</main>`,
		"unit.html":        `<main data-route="/units/:id"><h1>U</h1></main>`,
		"layouts/app.html": `<header><a data-link="unit">U</a><slot data-outlet></slot></header>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li>Units<ul data-fetch="ListUnits" data-each="items" data-link="unit" data-link-params="item.id" data-label-field="name"></ul></li>
<li>Ghosts<ul data-link="ghost"></ul></li>
<li>Plain<ul data-fetch="ListX"></ul></li>
<li data-page="home"></li>
</ul></nav>`,
	}
	site, _ := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{
		"data-link-params unit 1 true " + where("home.html", `unit" data-link-params`),
		"data-redirect-params unit 1 true " + where("home.html", `unit" data-redirect-params`),
		"data-link-params unit 0 false " + where("layouts/app.html", "unit"),
		"data-link-params unit 1 false " + where("sitemap.html", `unit" data-link-params`),
	}
	got := paramMappings(site)
	if len(got) != len(want) {
		t.Fatalf("got %d mappings: %+v", len(got), got)
	}
	for i, m := range got {
		rel := strings.TrimPrefix(m.Pos.File, site.Dir+"/")
		s := fmt.Sprintf("%s %s %d %v %s:%d:%d", m.Attr, m.Target.Name, len(m.Binds), m.RouteSource, rel, m.Pos.Line, m.Pos.Col)
		if s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
	}
}
