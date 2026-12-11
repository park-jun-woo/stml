//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml23StripUnread — data-strip-query 이름을 그 페이지가 query.*로 읽지 않으면 이름 위치에 진단한다(다른 페이지가 읽어도)
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml23StripUnread(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"read", map[string]string{"a.html": "<main data-fetch=\"GetA\" data-param-t=\"query.token\">\n  <form data-action=\"A\" data-strip-query=\"token\"></form>\n</main>\n"}, nil},
		{"unread", map[string]string{"a.html": "<main data-fetch=\"GetA\" data-param-t=\"query.token\">\n  <form data-action=\"A\" data-strip-query=\"token secret\"></form>\n</main>\n", "b.html": "<main data-fetch=\"GetB\" data-param-s=\"query.secret\"></main>\n"}, []string{
			"a.html:2:49 data-strip-query \"secret\" is not a query this page reads",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml23StripUnread(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
