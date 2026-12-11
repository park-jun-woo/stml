//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml41RouteParamMissing — 페이지 경로 마디에 없는 route.<이름>(대소문자 구분)을 그 원천 위치에 보고, 유도 경로·다른 원천은 넘긴다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml41RouteParamMissing(t *testing.T) {
	files := map[string]string{
		"a.html": `<main data-route="/a/:id">
<section data-fetch="GetA" data-param-id="route.id" data-param-q="query.q"><p data-bind="x"></p></section>
<a data-link="b" data-link-params="route.ID -> id">B</a>
</main>`,
		"b.html": `<main><section data-fetch="GetB" data-param-id="route.id"><p data-bind="x"></p></section></main>`,
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{where("a.html", "route.ID")}
	got := stml41RouteParamMissing(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-028@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "route.ID is not a segment of this page's route /a/:id" || got[0].Advice != "Add :ID to data-route, or fix the name (case matters)" {
		t.Errorf("message: %+v", got[0])
	}
}
