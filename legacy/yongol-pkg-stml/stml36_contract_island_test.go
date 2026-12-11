//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml36ContractIsland — 계약 전용 페이지 안의 아일랜드를 data-component 값 위치에 진단하고, 보통 페이지·레이아웃의 아일랜드는 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml36ContractIsland(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"ordinary page and layout", map[string]string{"a.html": "<main>\n  <section data-component=\"Chart\"></section>\n</main>\n", "c.html": "<main data-contract=\"CPage\">\n  <section data-fetch=\"GetA\"></section>\n</main>\n", "layouts/app.html": "<main>\n  <section data-component=\"Nav\"></section>\n  <slot data-outlet></slot>\n</main>\n"}, nil},
		{"contract page", map[string]string{"c.html": "<main data-contract=\"CPage\">\n  <section data-component=\"Chart\"></section>\n</main>\n"}, []string{
			"c.html:2:28 island \"Chart\" on a contract-only page",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml36ContractIsland(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
