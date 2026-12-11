//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml51LayoutLogout — 한 레이아웃의 둘째 data-logout부터 그 위치(값 없으면 속성 이름, 있으면 값)에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml51LayoutLogout(t *testing.T) {
	files := map[string]string{
		"a.html":           `<main><h1>A</h1></main>`,
		"layouts/one.html": `<header><button data-logout>Out</button><slot data-outlet></slot></header>`,
		"layouts/two.html": "<header><button data-logout>Out</button>\n<button data-logout=\"Logout\">Out</button>\n<button data-logout>Out</button><slot data-outlet></slot></header>",
	}
	site, diags := checkSite(t, files)
	want := []string{"layouts/two.html:2:22", "layouts/two.html:3:9"}
	got := stml51LayoutLogout(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-033@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "a second data-logout in this layout" || got[0].Advice != "A layout ends one session; keep one" {
		t.Errorf("message: %+v", got[0])
	}
}
