//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.itemAttr — 사이트맵 <li>의 data-page·data-index·data-menu·data-icon·data-roles·data-crumb-field·data-access를 읽고 그 밖은 foreign으로 보고
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestItemAttr(t *testing.T) {
	cases := []struct {
		name, attrs string
		want        []string
		ok          func(it *SitemapItem) bool
	}{
		{"every attribute", `data-page="a" data-index data-menu="false" data-icon="home" data-roles="admin" data-crumb-field="title" data-access="auth"`, nil,
			func(it *SitemapItem) bool {
				return it.Page.Name == "a" && it.Page.Pos.Col == 38 && it.Index && !it.Menu && it.Icon.Name == "home" && len(it.Roles) == 1 && it.CrumbField.Name == "title" && it.Access.Kind == "auth"
			}},
		{"foreign", `data-page="a" data-fetch="ListA"`, []string{"STP-006@1:41"},
			func(it *SitemapItem) bool { return it.Page.Name == "a" && it.Menu }},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap><ul><li `+c.attrs+`>A</li></ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(sm.Navs[0].Items[0]) {
			t.Errorf("%s: diags %v, want %v; item %+v", c.name, got, c.want, sm.Navs[0].Items[0])
		}
	}
}
