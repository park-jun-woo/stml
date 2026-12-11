//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml19DuplicateField — 한 action 안의 같은 요청 필드 입력 둘째를 진단하고, 라디오·value 있는 체크박스 묶음·다른 fieldset 경로·다른 action은 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml19DuplicateField(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"distinct", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <input data-field=\"name\">\n    <input type=\"radio\" data-field=\"kind\" value=\"a\">\n    <input type=\"radio\" data-field=\"kind\" value=\"b\">\n    <input type=\"checkbox\" data-field=\"roles\" value=\"admin\">\n    <input type=\"checkbox\" data-field=\"roles\" value=\"staff\">\n    <fieldset data-field=\"addr\"><input data-field=\"name\"></fieldset>\n    <p>x</p>\n  </form>\n  <form data-action=\"B\"><input data-field=\"name\"></form>\n</main>\n"}, nil},
		{"duplicate", map[string]string{"a.html": "<main>\n  <form data-action=\"A\">\n    <input data-field=\"name\">\n    <input data-field=\"name\">\n  </form>\n</main>\n"}, []string{
			"a.html:4:24 data-field \"name\" has a second input in action \"A\"",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml19DuplicateField(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
