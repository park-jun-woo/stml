//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml63SitemapIndex — 둘째 data-index, 필수 경로 마디가 있는 색인 페이지를 data-page 값 위치에 보고(페이지 아닌 항목·없는 페이지는 넘김)
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml63SitemapIndex(t *testing.T) {
	files := map[string]string{
		"home.html": `<main data-route="/home/:tab?"><h1>H</h1></main>`,
		"unit.html": `<main data-route="/units/:id"><h1>U</h1></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-index>Group</li>
<li data-page="home" data-index></li>
<li data-page="unit" data-index></li>
<li data-page="ghost" data-index></li>
<li data-page="unit"></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	// diags also hold STV-037 (ghost), -61 and -62 at these positions.
	want := []string{"sitemap.html:4:16", "sitemap.html:4:16", "sitemap.html:5:16"}
	got := stml63SitemapIndex(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-040@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "a second data-index" || got[1].Message != `the index page "unit" needs route values (/units/:id)` || got[2].Message != "a second data-index" {
		t.Errorf("messages: %+v", got)
	}
}
