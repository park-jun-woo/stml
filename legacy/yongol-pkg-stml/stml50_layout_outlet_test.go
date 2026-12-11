//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml50LayoutOutlet — 출구 없는 레이아웃은 뿌리 위치에, 둘째 <slot data-outlet>은 그 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml50LayoutOutlet(t *testing.T) {
	files := map[string]string{
		"a.html":            `<main><h1>A</h1></main>`,
		"layouts/bare.html": "\n<header><h1>No outlet</h1></header>",
		"layouts/one.html":  `<header><slot data-outlet></slot></header>`,
		"layouts/two.html":  "<header><slot data-outlet></slot>\n  <slot data-outlet></slot><slot data-outlet></slot></header>",
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{where("layouts/bare.html", "<header"), "layouts/two.html:2:3", "layouts/two.html:2:28"}
	got := stml50LayoutOutlet(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-032@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `layout "bare" has no <slot data-outlet>` || got[1].Message != "a second <slot data-outlet>" {
		t.Errorf("messages: %+v", got)
	}
}
