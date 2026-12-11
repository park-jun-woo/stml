//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml37ContractNoOps — op를 하나도 선언하지 않은 계약 전용 페이지를 뿌리 위치에 진단하고, fetch·action·uses 중 하나라도 있으면 조용하다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml37ContractNoOps(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"declares ops", map[string]string{"a.html": "<main>\n  <p>x</p>\n</main>\n", "d.html": "<main data-contract=\"DPage\">\n  <section data-fetch=\"GetA\"></section>\n</main>\n", "e.html": "<main data-contract=\"EPage\">\n  <form data-action=\"A\"></form>\n</main>\n", "f.html": "<main data-contract=\"FPage\">\n  <section data-uses=\"ListA\"></section>\n</main>\n"}, nil},
		{"no op", map[string]string{"c.html": "<main data-contract=\"CPage\">\n  <p></p>\n</main>\n"}, []string{
			"c.html:1:1 contract-only page \"c\" declares no operation",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml37ContractNoOps(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
