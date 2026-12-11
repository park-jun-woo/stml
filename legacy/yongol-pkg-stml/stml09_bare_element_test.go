//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml09BareElement — <template>·<slot>·<search>에 필요한 속성이 없으면 요소 위치에 진단하고, 있으면 조용하다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml09BareElement(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"with their attributes", map[string]string{"a.html": "<main>\n  <search data-for=\"L\"></search>\n  <form data-action=\"A\"><template data-outcome=\"*\" data-redirect=\"/x\"></template></form>\n  <p>x</p>\n</main>\n", "layouts/app.html": "<main>\n  <slot data-outlet></slot>\n</main>\n"}, nil},
		{"bare", map[string]string{"a.html": "<main>\n  <template></template>\n  <slot></slot>\n  <search></search>\n</main>\n"}, []string{
			"a.html:2:3 <template> without data-outcome means nothing in STML",
			"a.html:3:3 <slot> without data-outlet means nothing in STML",
			"a.html:4:3 <search> without data-for means nothing in STML",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml09BareElement(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
