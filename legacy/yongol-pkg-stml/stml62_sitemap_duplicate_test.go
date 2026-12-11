//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml62SitemapDuplicate — 사이트맵에 두 번째로 나온 페이지를 값 위치에 보고하고 첫 줄을 알려 준다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml62SitemapDuplicate(t *testing.T) {
	files := map[string]string{
		"a.html": `<main><h1>A</h1></main>`,
		"b.html": `<main><h1>B</h1></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="a"></li>
<li>Group<ul><li data-page="b"></li><li data-page="a"></li></ul></li>
</ul></nav>
<nav data-sitemap><ul><li data-page="a"></li></ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"sitemap.html:3:52", "sitemap.html:5:38"}
	got := stml62SitemapDuplicate(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-039@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[1].Message != `page "a" is already listed at line 2` {
		t.Errorf("message: %+v", got[1])
	}
}
