//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml64DynamicGroup — 어휘가 빠진 동적 그룹, data-entry 블록 안의 동적 그룹을 그 <ul> 위치에 보고한다(사이트맵 없으면 nil)
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml64DynamicGroup(t *testing.T) {
	if got := stml64DynamicGroup(&Site{}); got != nil {
		t.Errorf("no sitemap: %+v", got)
	}
	files := map[string]string{
		"a.html": `<main><h1>A</h1></main>`,
		"sitemap.html": `<nav data-sitemap><ul>
<li data-page="a"></li>
<li>Full<ul data-fetch="ListA" data-each="items" data-link="a" data-label-field="name"></ul></li>
<li>Part<ul data-fetch="ListB" data-link="a"></ul></li>
<li>Plain<ul><li>Leaf<ul data-each="items"></ul></li></ul></li>
</ul></nav>
<nav data-sitemap data-entry><ul><li>Pub<ul data-fetch="ListA" data-each="items" data-link="a" data-label-field="name"></ul></li></ul></nav>`,
	}
	site, diags := checkSite(t, files)
	want := []string{"sitemap.html:4:9", "sitemap.html:5:22", "sitemap.html:7:41"}
	got := stml64DynamicGroup(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-041@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "a dynamic menu group needs data-each, data-label-field" || got[2].Message != "a dynamic menu group in a data-entry block" {
		t.Errorf("messages: %+v", got)
	}
}
