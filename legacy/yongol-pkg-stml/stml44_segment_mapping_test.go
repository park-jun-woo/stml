//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml44SegmentMapping — 링크·이동·사이트맵 그룹의 짝 목록이 대상 경로 마디를 못 채우면 원천 또는 대상 이름 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml44SegmentMapping(t *testing.T) {
	files := map[string]string{
		"home.html": `<main data-route="/home/:id">
<a data-link="unit">U</a>
<a data-link="unit" data-link-params="route.id -> nope">N</a>
<a data-link="unit" data-link-params="route.id">ok</a>
<form data-action="Save" data-redirect="unit" data-redirect-params="uid, route.id -> uid"><button type="submit">s</button></form>
</main>`,
		"unit.html":        `<main data-route="/units/:uid"><h1>U</h1></main>`,
		"layouts/app.html": `<header><a data-link="unit" data-link-params="route.x -> uid">U</a><slot data-outlet></slot></header>`,
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{
		where("home.html", "unit\">U"),                                   // :uid not filled
		where("home.html", "route.id -> nope"),                           // :nope is not a segment
		where("home.html", "unit\" data-link-params=\"route.id -> nope"), // and :uid not filled
		where("home.html", "route.id -> uid"),                            // fills :uid twice
		where("layouts/app.html", "route.x"),                             // route.* in a layout
		where("layouts/app.html", "unit"),                                // and :uid not filled
	}
	got := stml44SegmentMapping(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s (%s)", i, s, want[i], f.Message)
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-030@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[3].Message != "data-redirect-params fills :uid twice" {
		t.Errorf("message: %+v", got[3])
	}
}
