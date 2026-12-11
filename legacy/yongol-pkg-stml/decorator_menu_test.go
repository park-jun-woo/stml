//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.menu — data-menu: "false"만 메뉴에서 숨기고, 빈 값·"true"는 유지, 그 밖 값은 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestMenu(t *testing.T) {
	cases := []struct {
		attr string
		menu bool
		want []string
	}{
		{`data-menu`, true, nil},
		{`data-menu="true"`, true, nil},
		{`data-menu="false"`, false, nil},
		{`data-menu="maybe"`, true, []string{"STP-007@1:52"}},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap><ul><li data-page="a" `+c.attr+`>A</li></ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || sm.Navs[0].Items[0].Menu != c.menu {
			t.Errorf("%s: diags %v, want %v; menu %v, want %v", c.attr, got, c.want, sm.Navs[0].Items[0].Menu, c.menu)
		}
	}
}
