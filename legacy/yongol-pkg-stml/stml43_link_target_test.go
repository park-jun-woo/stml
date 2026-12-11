//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml43LinkTarget — 페이지·레이아웃·사이트맵 동적 그룹의 data-link 중 없는 페이지를 그 값 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml43LinkTarget(t *testing.T) {
	files := map[string]string{
		"a.html":           "<main>\n<a data-link=\"b\">B</a>\n<a data-link=\"ghost\">G</a>\n</main>",
		"b.html":           `<main><h1>B</h1></main>`,
		"layouts/app.html": "<header>\n  <a data-link=\"nowhere\">N</a><slot data-outlet></slot></header>",
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="a"></li>
<li>Gs<ul data-fetch="ListG" data-each="items" data-link="lost" data-link-params="item.id" data-label-field="name"></ul></li>
<li>Bs<ul data-fetch="ListB" data-each="items" data-link="b" data-link-params="item.id" data-label-field="name"></ul></li>
<li>Plain<ul data-fetch="ListX"></ul></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{where("a.html", "ghost"), where("layouts/app.html", "nowhere"), where("sitemap.html", "lost")}
	got := stml43LinkTarget(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-029@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `data-link "ghost" is not a page` || got[0].Advice != "Use a page name (file name without .html)" {
		t.Errorf("message: %+v", got[0])
	}
}
