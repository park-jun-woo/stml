//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml31IslandReason — data-reason 없는 아일랜드를 data-component 값 위치에 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml31IslandReason(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"with reason", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\" data-reason=\"canvas\"></section>\n  <p>x</p>\n</main>\n"}, nil},
		{"without reason", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\" data-reason=\"canvas\"></section>\n  <section data-component=\"Map\"></section>\n</main>\n"}, []string{
			"a.html:3:28 island \"Map\" does not say why STML cannot express it",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml31IslandReason(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
