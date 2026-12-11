//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml54NavTarget — 안 풀리는 data-nav, 필수 경로 마디가 있는 페이지를 가리키는 data-nav를 값 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml54NavTarget(t *testing.T) {
	files := map[string]string{
		"home.html": `<main><h1>H</h1></main>`,
		"unit.html": `<main data-route="/units/:id/:tab?"><h1>U</h1></main>`,
		"list.html": `<main data-route="/list/:tab?"><h1>L</h1></main>`,
		"layouts/app.html": `<header><nav>
<a data-nav="home">H</a>
<a data-nav="ghost">G</a>
<a data-nav="/nowhere">N</a>
<a data-nav="unit">U</a>
<a data-nav="list">L</a>
<a data-nav="/units/7">U7</a>
</nav><slot data-outlet></slot></header>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"layouts/app.html:3:14", "layouts/app.html:4:14", "layouts/app.html:5:14"}
	got := stml54NavTarget(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-036@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	msgs := []string{`data-nav: "ghost" is not a page`, "data-nav: path /nowhere matches no page route", `data-nav page "unit" needs route values (/units/:id/:tab?)`}
	for i, m := range msgs {
		if got[i].Message != m {
			t.Errorf("#%d: message %q, want %q", i, got[i].Message, m)
		}
	}
}
