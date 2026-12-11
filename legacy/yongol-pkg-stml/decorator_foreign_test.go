//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.foreign — 사이트맵 요소가 읽지 않는 속성을 페이지 어휘·사이트맵 어휘(P06), 모르는 data-*(P05), 그 밖 HTML 속성(P04)으로 나눈다
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestForeign(t *testing.T) {
	cases := []struct {
		attr, want, msg string
	}{
		{`data-fetch="ListA"`, "STP-006@1:19", "data-fetch is not read on a sitemap <nav>"},
		{`data-page="a"`, "STP-006@1:19", "data-page is not read on a sitemap <nav>"},
		{`data-foo="a"`, "STP-005@1:19", "data-foo is not STML vocabulary"},
		{`style="x"`, "STP-004@1:19", "style is not allowed on a sitemap <nav>"},
	}
	for _, c := range cases {
		_, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap `+c.attr+`><ul><li data-page="a">A</li></ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, []string{c.want}) || ds[0].Message != c.msg {
			t.Errorf("%s: diags %v (%v), want %s %q", c.attr, got, ds, c.want, c.msg)
		}
	}
}
