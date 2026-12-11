//ff:func feature=stml type=test control=iteration dimension=1
//ff:what stml10PrefillSource — data-prefill이 같은 페이지의 data-fetch가 아니면(다른 페이지의 fetch여도) 값 위치에 진단한다
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestStml10PrefillSource(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"same page fetch", map[string]string{"a.html": "<main>\n  <section data-fetch=\"GetA\"></section>\n  <form data-action=\"UpdateA\" data-prefill=\"GetA\"></form>\n</main>\n"}, nil},
		{"fetch of another page", map[string]string{"a.html": "<main>\n  <section data-fetch=\"GetA\"></section>\n  <form data-action=\"UpdateA\" data-prefill=\"GetA\"></form>\n  <form data-action=\"UpdateB\" data-prefill=\"GetB\"></form>\n</main>\n", "b.html": "<main>\n  <section data-fetch=\"GetB\"></section>\n</main>\n"}, []string{
			"a.html:4:45 data-prefill \"GetB\" is not a data-fetch of this page",
		}},
	}
	for _, c := range cases {
		site, _ := checkSite(t, c.files)
		var got []string
		for _, f := range stml10PrefillSource(site) {
			got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(f.Pos.File), f.Pos.Line, f.Pos.Col, f.Message))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
