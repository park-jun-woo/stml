//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml60SitemapPage — 사이트맵 data-page 중 없는 페이지를 값 위치에 보고(그룹 항목·하위 항목 포함)
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml60SitemapPage(t *testing.T) {
	files := map[string]string{
		"a.html": `<main><h1>A</h1></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="a"></li>
<li data-page="ghost"></li>
<li>Group<ul><li data-page="lost"></li></ul></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"sitemap.html:3:16", "sitemap.html:4:29"}
	got := stml60SitemapPage(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-037@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `data-page "ghost" is not a page` {
		t.Errorf("message: %+v", got[0])
	}
}
