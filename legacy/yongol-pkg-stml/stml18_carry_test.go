//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml18Carry — data-carry가 페이지 이름 redirect 없이 쓰이면 그 이름에, 아무 redirect도 넘기지 않는 carry.* 읽기는 원천 위치에 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml18Carry(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"carried", map[string]string{"a.html": "<main>\n  <form data-action=\"A\" data-redirect=\"b\" data-carry=\"id\"></form>\n  <form data-action=\"D\"><template data-outcome=\"*\" data-redirect=\"b\" data-carry=\"other\"></template></form>\n</main>\n", "b.html": "<main data-fetch=\"GetB\" data-param-id=\"carry.id\" data-param-o=\"carry.other\" data-param-q=\"query.q\"></main>\n"}, nil},
		{"not carried", map[string]string{"a.html": "<main>\n  <form data-action=\"A\" data-redirect=\"b\" data-carry=\"id\"></form>\n  <form data-action=\"B\" data-redirect=\"/x\" data-carry=\"token\"></form>\n  <form data-action=\"C\" data-carry=\"n\"></form>\n</main>\n", "b.html": "<main data-fetch=\"GetB\" data-param-id=\"carry.id\" data-param-o=\"carry.other\"></main>\n"}, []string{
			"a.html:3:56 data-carry \"token\" has no page to go to",
			"a.html:4:37 data-carry \"n\" has no page to go to",
			"b.html:1:64 carry.other is read but no redirect to page \"b\" carries it",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml18Carry(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
