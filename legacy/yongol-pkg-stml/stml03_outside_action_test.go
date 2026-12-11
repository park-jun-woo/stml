//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml03OutsideAction — 행동 안 전용 속성이 data-action 밖에 있으면 그 속성 위치에, 안에 있으면 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml03OutsideAction(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"inside an action", map[string]string{"a.html": "<main>\n  <form data-action=\"A\"><input data-field=\"y\"><p data-on-error>e</p><p data-on-success>s</p></form>\n</main>\n"}, nil},
		{"outside every action", map[string]string{"a.html": "<main>\n  <input data-field=\"x\">\n  <p data-on-error>e</p>\n  <p data-on-success>s</p>\n  <template data-outcome=\"*\"></template>\n  <input data-confirm-input>\n  <section data-component=\"Pick\" data-emit=\"change -> value\"></section>\n</main>\n"}, []string{
			"a.html:2:10 data-field sits outside every data-action",
			"a.html:3:6 data-on-error sits outside every data-action",
			"a.html:4:6 data-on-success sits outside every data-action",
			"a.html:5:13 data-outcome sits outside every data-action",
			"a.html:6:10 data-confirm-input sits outside every data-action",
			"a.html:7:34 data-emit sits outside every data-action",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml03OutsideAction(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
