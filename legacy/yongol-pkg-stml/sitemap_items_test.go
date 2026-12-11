//ff:func feature=stml type=test control=iteration dimension=1
//ff:what sitemapItems — 사이트맵이 없으면 nil, 있으면 블록 순서·깊이 우선으로 모든 항목
package stml

import "testing"

func TestSitemapItems(t *testing.T) {
	if sitemapItems(&Site{}) != nil {
		t.Error("no sitemap: want nil")
	}
	site := &Site{Sitemap: &Sitemap{Navs: []*SitemapNav{
		{Items: []*SitemapItem{{Label: "a", Children: []*SitemapItem{{Label: "b"}}}, {Label: "c"}}},
		{Items: []*SitemapItem{{Label: "d"}}},
	}}}
	var labels string
	for _, it := range sitemapItems(site) {
		labels += it.Label
	}
	if labels != "abcd" {
		t.Errorf("got %q, want abcd", labels)
	}
}
