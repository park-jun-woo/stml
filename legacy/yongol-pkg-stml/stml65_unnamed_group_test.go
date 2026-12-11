//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml65UnnamedGroup — 페이지도 외부 링크도 이름 글자도 없는 항목을 그 <li> 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml65UnnamedGroup(t *testing.T) {
	files := map[string]string{
		"a.html": `<main><h1>A</h1></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="a"></li>
<li>Named<ul><li data-page="a"></li></ul></li>
<li><a href="https://x.example">X</a></li>
  <li><ul><li data-page="a"></li></ul></li>
</ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"sitemap.html:5:3"}
	got := stml65UnnamedGroup(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STL-008@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "a sitemap group without a label" {
		t.Errorf("message: %+v", got[0])
	}
}
