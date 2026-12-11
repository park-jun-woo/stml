//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml66AccessConflict — 뿌리 data-access가 사이트맵이 주는 접근(블록·상위 항목 물려받기 포함)과 다르면 뿌리 값 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml66AccessConflict(t *testing.T) {
	files := map[string]string{
		"a.html":      `<main data-access="auth"><h1>A</h1></main>`,
		"b.html":      `<main data-access="guest"><h1>B</h1></main>`,
		"c.html":      `<main><h1>C</h1></main>`,
		"d.html":      `<main data-access="pending:mfa"><h1>D</h1></main>`,
		"e.html":      `<main data-access="public"><h1>E</h1></main>`,
		"verify.html": `<main data-access="pending:otp"><h1>V</h1></main>`,
		"sitemap.html": `<nav data-sitemap data-access="guest"><ul>
<li data-page="a"></li>
<li data-page="b"></li>
<li data-page="c"></li>
<li>G<ul><li data-page="d" data-access="pending:mfa"></li></ul></li>
<li data-page="verify" data-access="pending:mfa"></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"a.html:1:20", "verify.html:1:20"}
	got := stml66AccessConflict(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-042@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != `data-access "auth" here, but the sitemap gives page "a" "guest" (line 1)` || got[1].Message != `data-access "pending:otp" here, but the sitemap gives page "verify" "pending:mfa" (line 6)` {
		t.Errorf("messages: %+v", got)
	}
	if got := stml66AccessConflict(&Site{Pages: []*Page{{Name: "empty"}}}); got != nil {
		t.Errorf("page without root: %+v", got)
	}
}
