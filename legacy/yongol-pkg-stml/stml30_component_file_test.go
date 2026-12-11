//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml30ComponentFile — components/<이름>.tsx가 없는 아일랜드를 이름 위치에 진단하고(레이아웃 포함), 파일이 있거나 계약 전용 페이지면 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml30ComponentFile(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"files present, contract page", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\" data-reason=\"x\"></section>\n</main>\n", "c.html": "<main data-contract=\"CPage\">\n  <section data-component=\"Map\"></section>\n</main>\n", "components/Chart.tsx": "export default function Chart() {}\n", "layouts/app.html": "<main>\n  <slot data-outlet></slot>\n</main>\n"}, nil},
		{"missing", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\" data-reason=\"x\"></section>\n  <section data-component=\"Map\" data-reason=\"x\"></section>\n</main>\n", "components/Chart.tsx": "export default function Chart() {}\n", "layouts/app.html": "<main>\n  <section data-component=\"Nav\"></section>\n  <slot data-outlet></slot>\n</main>\n"}, []string{
			"a.html:3:28 component \"Map\" has no components/Map.tsx",
			"app.html:2:28 component \"Nav\" has no components/Nav.tsx",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml30ComponentFile(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
