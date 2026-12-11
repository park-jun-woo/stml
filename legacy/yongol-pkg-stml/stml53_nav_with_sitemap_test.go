//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml53NavWithSitemap — sitemap.html이 있을 때만 레이아웃 data-nav를 값 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml53NavWithSitemap(t *testing.T) {
	files := map[string]string{
		"a.html":           `<main><h1>A</h1></main>`,
		"layouts/app.html": "<header><nav>\n  <a data-nav=\"a\">A</a><a data-nav=\"/a\">A</a></nav><slot data-outlet></slot></header>",
	}
	site, diags := checkSite(t, files)
	if got := stml53NavWithSitemap(site); got != nil {
		t.Errorf("without sitemap: %+v", got)
	}
	files["sitemap.html"] = `<nav data-sitemap><ul><li data-page="a"></li></ul></nav>`
	site, diags = checkSite(t, files)
	want := []string{"layouts/app.html:2:16", "layouts/app.html:2:37"}
	got := stml53NavWithSitemap(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-035@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "data-nav in a layout while sitemap.html declares the menu" {
		t.Errorf("message: %+v", got[0])
	}
}
