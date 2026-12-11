//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml22LoadWithInput — 진입 시 실행 action 안의 data-field를 값 위치에 진단하고, 보통 action은 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml22LoadWithInput(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"user action", map[string]string{"a.html": "<main>\n  <form data-action=\"B\"><input data-field=\"y\"></form>\n  <form data-action=\"C\" data-trigger=\"load\" data-param-id=\"query.id\"></form>\n</main>\n"}, nil},
		{"load action with input", map[string]string{"a.html": "<main>\n  <form data-action=\"A\" data-trigger=\"load\"><input data-field=\"x\"><p>t</p></form>\n</main>\n"}, []string{
			"a.html:2:64 action \"A\" runs on page load, so data-field \"x\" is never filled",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml22LoadWithInput(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
