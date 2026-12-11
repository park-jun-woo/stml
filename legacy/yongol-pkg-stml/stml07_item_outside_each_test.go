//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml07ItemOutsideEach — item.* 원천이 data-each 밖에 있으면 원천 위치에 진단하고, 행 안이거나 다른 원천이면 조용하다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml07ItemOutsideEach(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"inside a row", map[string]string{"a.html": "<main>\n  <section data-fetch=\"L\">\n    <ul data-each=\"rows\"><li><a data-link=\"b\" data-link-params=\"item.id\">x</a></li></ul>\n  </section>\n</main>\n"}, nil},
		{"outside", map[string]string{"a.html": "<main>\n  <section data-fetch=\"L\" data-param-id=\"item.id\" data-param-q=\"query.q\">\n  </section>\n</main>\n"}, []string{
			"a.html:2:42 item.id is used outside every data-each",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml07ItemOutsideEach(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
