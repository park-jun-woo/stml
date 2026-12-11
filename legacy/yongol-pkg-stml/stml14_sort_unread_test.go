//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml14SortUnread — query.sort를 읽지 않는 fetch의 data-default-sort 키와 정렬 머리글을 진단하고, 읽는 fetch나 fetch 없는 경우는 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml14SortUnread(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"reads sort", map[string]string{"a.html": "<main>\n  <table data-fetch=\"ListB\" data-default-sort=\"name desc\" data-param-sort=\"query.sort\">\n    <tr><th data-sort-key=\"name\">N</th></tr>\n  </table>\n  <section data-default-sort=\"name asc\"></section>\n  <table><tr><th data-sort-key=\"x\">x</th></tr></table>\n</main>\n"}, nil},
		{"does not read sort", map[string]string{"a.html": "<main>\n  <table data-fetch=\"ListA\" data-default-sort=\"name asc\" data-param-q=\"query.q\">\n    <tr><th data-sort-key=\"name\">N</th></tr>\n  </table>\n</main>\n"}, []string{
			"a.html:2:48 data-fetch \"ListA\" does not read query.sort, so data-default-sort has no effect",
			"a.html:3:28 data-fetch \"ListA\" does not read query.sort, so the header cannot sort",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml14SortUnread(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
