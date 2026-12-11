//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml11GuardOp — 조건식의 <Op>.* 참조가 이 페이지의 data-fetch가 아니면 참조 위치에 진단하고, 필드 참조나 같은 페이지 fetch는 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml11GuardOp(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"own fetch", map[string]string{"a.html": "<main>\n  <section data-fetch=\"ListA\" data-state=\"ListA.loading\"></section>\n  <p data-state=\"ready\">y</p>\n</main>\n"}, nil},
		{"other op", map[string]string{"a.html": "<main>\n  <section data-fetch=\"ListA\"></section>\n  <p data-state=\"ListB.loading\">x</p>\n</main>\n", "b.html": "<main>\n  <section data-fetch=\"ListB\"></section>\n</main>\n"}, []string{
			"a.html:3:18 ListB is not a data-fetch of this page",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml11GuardOp(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
