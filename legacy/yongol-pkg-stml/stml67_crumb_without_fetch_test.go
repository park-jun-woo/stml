//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml67CrumbWithoutFetch — data-crumb-field 항목의 페이지에 data-fetch가 없으면 crumb 값 위치에 보고(fetch 있는 페이지·없는 페이지·crumb 없는 항목은 넘김)
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml67CrumbWithoutFetch(t *testing.T) {
	files := map[string]string{
		"plain.html": `<main><h1>P</h1></main>`,
		"unit.html":  `<main><section data-fetch="GetUnit"><h1 data-bind="name"></h1></section></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="plain" data-crumb-field="title"></li>
<li data-page="unit" data-crumb-field="name"></li>
<li data-page="ghost" data-crumb-field="name"></li>
<li data-page="plain"></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"sitemap.html:2:41"}
	got := stml67CrumbWithoutFetch(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-043@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `data-crumb-field "title": page "plain" declares no data-fetch` {
		t.Errorf("message: %+v", got[0])
	}
	crumbOnly := &Site{Sitemap: &Sitemap{Navs: []*SitemapNav{{Items: []*SitemapItem{{CrumbField: &Ref{Name: "x"}}}}}}}
	if got := stml67CrumbWithoutFetch(crumbOnly); got != nil {
		t.Errorf("crumb without page: %+v", got)
	}
}
