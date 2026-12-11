//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml12SearchTarget — <search data-for>가 이 페이지 fetch가 아니면 data-for 값에, fetch가 읽지 않는 data-param이면 그 값에 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml12SearchTarget(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"read", map[string]string{"a.html": "<main>\n  <section data-fetch=\"ListA\" data-param-q=\"query.q\" data-param-limit=\"10\"></section>\n  <search data-for=\"ListA\"><input data-param=\"q\"></search>\n</main>\n"}, nil},
		{"unread and unknown", map[string]string{"a.html": "<main>\n  <section data-fetch=\"ListA\" data-param-q=\"query.q\" data-param-limit=\"10\"></section>\n  <search data-for=\"ListA\"><input data-param=\"q\"><input data-param=\"status\"></search>\n  <search data-for=\"ListB\"><input data-param=\"q\"></search>\n  <p>x</p>\n</main>\n"}, []string{
			"a.html:3:69 data-fetch \"ListA\" does not read query.status",
			"a.html:4:21 data-for \"ListB\" is not a data-fetch of this page",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml12SearchTarget(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
