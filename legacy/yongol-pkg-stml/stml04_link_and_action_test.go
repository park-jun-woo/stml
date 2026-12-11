//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml04LinkAndAction — data-link와 data-action이 한 요소에 같이 있으면 요소 위치에 진단하고, 따로 있으면 조용하다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml04LinkAndAction(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"separate", map[string]string{"a.html": "<main>\n  <a data-link=\"b\">b</a>\n  <button data-action=\"Go\">y</button>\n</main>\n"}, nil},
		{"both", map[string]string{"a.html": "<main>\n  <button data-link=\"b\" data-action=\"Go\">x</button>\n</main>\n"}, []string{
			"a.html:2:3 <button> declares both data-link \"b\" and data-action \"Go\"",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml04LinkAndAction(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
