//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml05NestedInAction — data-action 안의 data-action·data-fetch를 값 위치에 진단하고, 형제로 놓인 것은 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml05NestedInAction(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"siblings", map[string]string{"a.html": "<main>\n  <form data-action=\"A\"><p>x</p></form>\n  <section data-fetch=\"L\"></section>\n  <form data-action=\"B\"></form>\n</main>\n"}, nil},
		{"nested", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <button data-action=\"B\">b</button>\n    <section data-fetch=\"L\"></section>\n    <p>x</p>\n  </form>\n</main>\n"}, []string{
			"a.html:3:26 data-action \"B\" sits inside data-action \"A\"",
			"a.html:4:26 data-fetch \"L\" sits inside data-action \"A\"",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml05NestedInAction(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
