//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml17Outcomes — 결과 분기에 "*"가 없거나 둘이거나, 분기에 data-redirect가 없거나, action에도 data-redirect가 있으면 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml17Outcomes(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"well formed", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <template data-outcome=\"ok\" data-redirect=\"/a\"></template>\n    <template data-outcome=\"*\" data-redirect=\"/b\"></template>\n  </form>\n  <form data-action=\"C\" data-redirect=\"/c\"><p>x</p></form>\n</main>\n"}, nil},
		{"no default", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <template data-outcome=\"ok\" data-redirect=\"/a\"></template>\n  </form>\n</main>\n"}, []string{
			"a.html:2:3 the outcome branches have no \"*\" branch, so some responses go nowhere",
		}},
		{"two defaults, no redirect, action redirect", map[string]string{"a.html": "<main>\n  <form data-action=\"B\" data-redirect=\"/x\">\n    <template data-outcome=\"*\" data-redirect=\"/b\"></template>\n    <template data-outcome=\"*\"></template>\n  </form>\n</main>\n"}, []string{
			"a.html:4:5 an outcome branch has no data-redirect",
			"a.html:4:5 a second \"*\" outcome branch",
			"a.html:2:40 data-redirect on an action that also has outcome branches",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml17Outcomes(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
