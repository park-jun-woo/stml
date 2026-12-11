//ff:func feature=stml type=test control=iteration dimension=1
//ff:what menuItems — data-menu="false" 가지 전체와 세 단계 아래는 메뉴에서 빠진다
package stml

import "testing"

func TestMenuItems(t *testing.T) {
	deep := &SitemapItem{Label: "d", Menu: true}
	two := &SitemapItem{Label: "b", Menu: true, Children: []*SitemapItem{deep}}
	hidden := &SitemapItem{Label: "h", Children: []*SitemapItem{{Label: "x", Menu: true}}}
	top := &SitemapItem{Label: "a", Menu: true, Children: []*SitemapItem{two, hidden}}
	var labels string
	for _, it := range menuItems([]*SitemapItem{top, {Label: "c", Menu: true}}, 1) {
		labels += it.Label
	}
	if labels != "abc" {
		t.Errorf("got %q, want abc", labels)
	}
}
