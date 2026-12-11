//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml06NoDataSource — data-fetch 밖의 data-bind·data-each·data-sort-key를 값 위치에 진단하고, fetch 안이나 fetch 요소 자신의 data-each는 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml06NoDataSource(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"inside a fetch", map[string]string{"a.html": "<main>\n  <ul data-fetch=\"L\" data-each=\"items\"><li data-bind=\"name\"></li></ul>\n  <table data-fetch=\"L\"><tr><th data-sort-key=\"name\">N</th></tr></table>\n</main>\n"}, nil},
		{"action success message", map[string]string{"a.html": "<main>\n  <form data-action=\"A\"><p data-on-success>sent to <span data-bind=\"email\"></span></p><p data-on-success data-bind=\"email\"></p></form>\n</main>\n"}, nil},
		{"no fetch", map[string]string{"a.html": "<main>\n  <span data-bind=\"x\"></span>\n  <ul data-each=\"items\"></ul>\n  <p>x</p>\n  <table><tr><th data-sort-key=\"name\">N</th></tr></table>\n</main>\n"}, []string{
			"a.html:2:20 data-bind \"x\" has no data-fetch around it",
			"a.html:3:18 data-each \"items\" has no data-fetch around it",
			"a.html:5:33 data-sort-key \"name\" has no data-fetch around it",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml06NoDataSource(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
