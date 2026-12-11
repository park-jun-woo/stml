//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.groupAttr — 동적 메뉴 묶음 <ul>의 data-fetch·data-each·data-link·data-link-params·data-label-field를 읽고 그 밖은 foreign으로 보고
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestGroupAttr(t *testing.T) {
	cases := []struct {
		name, ul string
		want     []string
		ok       func(g *SitemapGroup) bool
	}{
		{"every attribute", `<ul data-fetch="ListB" data-each="items" data-link="b" data-link-params="item.id" data-label-field="name" style="c"></ul>`, []string{"STP-004@1:134"},
			func(g *SitemapGroup) bool {
				return g.Fetch.Name == "ListB" && g.Fetch.Pos.Col == 44 && g.Each.Name == "items" && g.Link.Name == "b" && len(g.LinkParams) == 1 && g.LabelField.Name == "name"
			}},
		{"misplaced page vocabulary", `<ul data-each="items" data-page="a"></ul>`, []string{"STP-006@1:50"},
			func(g *SitemapGroup) bool { return g.Each.Name == "items" && g.Fetch == nil }},
	}
	for _, c := range cases {
		sm, ds := ParseSitemap("sitemap.html", []byte(`<nav data-sitemap><ul><li>G`+c.ul+`</li></ul></nav>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(sm.Navs[0].Items[0].Group) {
			t.Errorf("%s: diags %v, want %v; group %+v", c.name, got, c.want, sm.Navs[0].Items[0].Group)
		}
	}
}
