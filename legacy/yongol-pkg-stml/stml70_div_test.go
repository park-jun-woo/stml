//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml70Div — 역할 없는 <div>를 그 '<' 위치에 보고(레이아웃 뿌리, 아일랜드·행동·조회 div는 넘김)
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStml70Div(t *testing.T) {
	files := map[string]string{
		"a.html": `<div>
  <div><p>x</p></div>
  <div data-fetch="GetA"><p data-bind="x"></p></div>
  <div data-action="Save"><button type="submit">s</button></div>
  <div data-component="Chart"></div>
</div>`,
		"layouts/app.html": "<div><header><slot data-outlet></slot></header>\n<div>footer</div></div>",
	}
	site, diags := checkSite(t, files)
	want := []string{"a.html:1:1", "a.html:2:3", "layouts/app.html:2:1"}
	got := stml70Div(site)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, f := range got {
		if s := fmt.Sprintf("%s:%d:%d", strings.TrimPrefix(f.Pos.File, site.Dir+"/"), f.Pos.Line, f.Pos.Col); s != want[i] {
			t.Errorf("#%d: got %s, want %s", i, s, want[i])
		}
		if !slices.Contains(diags, fmt.Sprintf("STL-009@%d:%d", f.Pos.Line, f.Pos.Col)) {
			t.Errorf("#%d: Check does not report it: %v", i, diags)
		}
	}
	if got[0].Message != "<div> says nothing about its content" {
		t.Errorf("message: %+v", got[0])
	}
}
