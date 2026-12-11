//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml52LayoutRef — 페이지 뿌리·사이트맵 블록의 data-layout 중 없는 레이아웃을 값 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml52LayoutRef(t *testing.T) {
	files := map[string]string{
		"a.html":           `<main data-layout="ghost"><h1>A</h1></main>`,
		"b.html":           `<main data-layout="app"><h1>B</h1></main>`,
		"c.html":           `<main><h1>C</h1></main>`,
		"layouts/app.html": `<header><slot data-outlet></slot></header>`,
		"sitemap.html":     "<nav data-sitemap data-layout=\"app\"><ul><li data-page=\"a\"></li></ul></nav>\n<nav data-sitemap data-layout=\"lost\"><ul><li data-page=\"b\"></li></ul></nav>\n<nav data-sitemap><ul><li data-page=\"c\"></li></ul></nav>",
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{where("a.html", "ghost"), where("sitemap.html", "lost")}
	got := stml52LayoutRef(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-034@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `data-layout "ghost" is not a layout in layouts/` {
		t.Errorf("message: %+v", got[0])
	}
	if got := stml52LayoutRef(&Site{Pages: []*Page{{Name: "empty"}}}); got != nil {
		t.Errorf("page without root, no sitemap: %+v", got)
	}
}
