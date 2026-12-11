//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml40RouteCollision — 파라미터 이름만 다른 경로(명시·유도)에 놓인 뒤 페이지를 그 뿌리 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml40RouteCollision(t *testing.T) {
	files := map[string]string{
		"a.html":           `<main data-route="/units/:id"><h1>A</h1></main>`,
		"b.html":           "<main data-route=\"/x\"><h1>B</h1></main>",
		"c.html":           "\n  <main data-route=\"/units/:UnitID\"><h1>C</h1></main>",
		"unit-detail.html": `<main><section data-fetch="GetUnit" data-param-id="route.k"><p data-bind="x"></p></section></main>`,
		"x.html":           `<main><h1>X</h1></main>`,
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	// c repeats a; unit-detail derives /units/:k, the same shape; x derives
	// /x, which b declares.
	want := []string{where("c.html", "<main"), where("unit-detail.html", "<main"), where("x.html", "<main")}
	got := stml40RouteCollision(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-027@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `page "c" is mounted at /units/:UnitID, the same route as page "a"` || got[0].Advice != "Give one of them a different data-route" {
		t.Errorf("message: %+v", got[0])
	}
}
