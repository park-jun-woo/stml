//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml13LinkQueryUnread — data-link-query 항목의 쿼리를 대상 페이지가 읽지 않으면 쿼리 이름 위치에 진단하고, 대상이 없거나 읽으면 조용하다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml13LinkQueryUnread(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"read", map[string]string{"a.html": "<main>\n  <a data-link=\"b\" data-link-query=\"'x' -> q\">b</a>\n</main>\n", "b.html": "<main data-fetch=\"ListB\" data-param-q=\"query.q\"></main>\n"}, nil},
		{"unread", map[string]string{"a.html": "<main>\n  <a data-link=\"b\" data-link-query=\"'x' -> q, 'y' -> r\">b</a>\n  <a data-link=\"zz\" data-link-query=\"'x' -> q\">z</a>\n  <a href=\"/x\">x</a>\n</main>\n", "b.html": "<main data-fetch=\"ListB\" data-param-q=\"query.q\"></main>\n"}, []string{
			"a.html:2:54 page \"b\" does not read query.r",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml13LinkQueryUnread(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
