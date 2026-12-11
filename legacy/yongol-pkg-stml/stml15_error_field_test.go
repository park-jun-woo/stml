//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml15ErrorField — data-error-field가 같은 action의 data-field가 아니면 값 위치에 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml15ErrorField(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"field of the action", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <input data-field=\"email\">\n    <p data-on-error=\"409\" data-error-field=\"email\">dup</p>\n  </form>\n</main>\n"}, nil},
		{"field of another action", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <input data-field=\"email\">\n    <p data-on-error=\"400\" data-error-field=\"name\">bad</p>\n  </form>\n  <form data-action=\"B\"><input data-field=\"name\"></form>\n</main>\n"}, []string{
			"a.html:4:46 data-error-field \"name\" is not a data-field of action \"A\"",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml15ErrorField(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
