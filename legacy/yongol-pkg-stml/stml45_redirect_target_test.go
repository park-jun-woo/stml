//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml45RedirectTarget — 안 풀리는 data-redirect를 값 위치에, 고정 경로에 붙은 data-redirect-params를 첫 원천 위치에 보고한다
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml45RedirectTarget(t *testing.T) {
	files := map[string]string{
		"a.html": `<main>
<form data-action="A" data-redirect="/ghost"><button type="submit">s</button></form>
<form data-action="B" data-redirect="ghost"><button type="submit">s</button></form>
<form data-action="C" data-redirect="/b" data-redirect-params="id, route.x -> y"><button type="submit">s</button></form>
<form data-action="D" data-redirect="b"><button type="submit">s</button></form>
<form data-action="E" data-redirect="/"><button type="submit">s</button></form>
</main>`,
		"b.html": `<main><h1>B</h1></main>`,
	}
	site, diags := checkSite(t, files)
	where := func(file, needle string) string {
		src := files[file]
		i := strings.Index(src, needle)
		return fmt.Sprintf("%s:%d:%d", file, 1+strings.Count(src[:i], "\n"), i-strings.LastIndex(src[:i], "\n"))
	}
	want := []string{where("a.html", "/ghost"), "a.html:3:38", where("a.html", "id, route")}
	got := stml45RedirectTarget(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STV-031@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "data-redirect: path /ghost matches no page route" || got[1].Message != `data-redirect: "ghost" is not a page` || got[2].Message != "data-redirect-params with a static path: there are no segments to fill" {
		t.Errorf("messages: %+v", got)
	}
}
