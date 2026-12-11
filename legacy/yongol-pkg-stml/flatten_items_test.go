//ff:func feature=stml type=test control=iteration dimension=1
//ff:what flattenItems — 항목 트리를 깊이 우선(부모, 자식들, 다음 형제)으로 편다
package stml

import "testing"

func TestFlattenItems(t *testing.T) {
	c := &SitemapItem{Label: "c"}
	b := &SitemapItem{Label: "b", Children: []*SitemapItem{c}}
	a := &SitemapItem{Label: "a", Children: []*SitemapItem{b}}
	d := &SitemapItem{Label: "d"}
	got := flattenItems([]*SitemapItem{a, d})
	var labels string
	for _, it := range got {
		labels += it.Label
	}
	if labels != "abcd" {
		t.Errorf("got %q, want abcd", labels)
	}
	if flattenItems(nil) != nil {
		t.Error("nil items: want nil")
	}
}
