//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml61SitemapItemKind — 페이지이면서 외부 링크인 항목은 href 값 위치에, 페이지 아닌 항목의 crumb·index·menu는 속성 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml61SitemapItemKind(t *testing.T) {
	files := map[string]string{
		"a.html": `<main><h1>A</h1></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="a" data-index data-menu="false"><a href="https://x.example">X</a></li>
<li data-index data-icon="home">Group</li>
<li data-menu="false"><a href="https://y.example">Y</a></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"sitemap.html:2:57", "sitemap.html:3:5", "sitemap.html:4:5"}
	got := stml61SitemapItemKind(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-038@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "an entry with both data-page and an <a href>" || got[1].Message != "data-index on an entry without data-page" || got[2].Message != "data-menu on an entry without data-page" {
		t.Errorf("messages: %+v", got)
	}
}
