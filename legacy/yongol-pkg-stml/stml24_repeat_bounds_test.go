//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml24RepeatBounds — 반복 묶음의 data-min이 data-max보다 크면 요소 위치에 진단하고, 상한이 없거나 범위가 맞으면 조용하다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml24RepeatBounds(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"in range", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <fieldset data-field=\"b\" data-min=\"3\"></fieldset>\n    <fieldset data-field=\"c\" data-min=\"1\" data-max=\"3\"></fieldset>\n    <fieldset data-field=\"d\" data-min=\"2\" data-max=\"2\"></fieldset>\n  </form>\n</main>\n"}, nil},
		{"min over max", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <fieldset data-field=\"a\" data-min=\"3\" data-max=\"1\"></fieldset>\n  </form>\n</main>\n"}, []string{
			"a.html:3:5 data-min 3 is greater than data-max 1",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml24RepeatBounds(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
