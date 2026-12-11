//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml42RouteSegmentUnused — data-route 마디 중 아무 route.*도 읽지 않는 것을 data-route 값 위치에 보고(유도 경로·뿌리 없는 페이지는 넘김)
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml42RouteSegmentUnused(t *testing.T) {
	files := map[string]string{
		"a.html": "<main\n  data-route=\"/a/:id/:tab?/:Other\"><section data-fetch=\"GetA\" data-param-id=\"route.id\" data-param-o=\"query.Other\"><p data-bind=\"x\"></p></section></main>",
		"b.html": `<main><section data-fetch="GetB" data-param-id="route.id"><p data-bind="x"></p></section></main>`,
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	at := where("a.html", "/a/:id")
	want := []string{at, at}
	got := stml42RouteSegmentUnused(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STL-007@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "segment :tab of data-route is read by no route.tab" || got[0].Advice != `Read it (data-param-*="route.tab") or drop it from the route` || !strings.Contains(got[1].Message, ":Other") {
		t.Errorf("messages: %+v", got)
	}
	if got := stml42RouteSegmentUnused(&Site{Pages: []*Page{{Name: "empty"}}}); got != nil {
		t.Errorf("page without root: %+v", got)
	}
}
