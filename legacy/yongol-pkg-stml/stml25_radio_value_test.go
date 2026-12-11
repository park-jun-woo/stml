//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml25RadioValue — value 없는 라디오 입력을 요소 위치에 진단하고, value 있는 라디오와 다른 입력은 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml25RadioValue(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"with value", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <input type=\"radio\" data-field=\"k\" value=\"a\">\n    <input type=\"text\" data-field=\"t\">\n  </form>\n</main>\n"}, nil},
		{"without value", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <input type=\"radio\" data-field=\"k\" value=\"a\">\n    <input type=\"radio\" data-field=\"k\">\n  </form>\n</main>\n"}, []string{
			"a.html:4:5 a radio input without value",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml25RadioValue(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
