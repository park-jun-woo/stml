//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml35ContractText — 계약 전용 페이지의 글자를 글자 위치에 진단하고, 보통 페이지의 글자는 진단하지 않는다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml35ContractText(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"ordinary page", map[string]string{"a.html": "<main>\n  <h1>Title</h1>\n</main>\n", "c.html": "<main data-contract=\"CPage\">\n  <section data-fetch=\"GetA\"></section>\n</main>\n"}, nil},
		{"contract page", map[string]string{"c.html": "<main data-contract=\"CPage\">\n  <h1>Title</h1>\n  <section data-fetch=\"GetA\"></section>\n</main>\n"}, []string{
			"c.html:2:7 text on a contract-only page is not generated and is ignored",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml35ContractText(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
