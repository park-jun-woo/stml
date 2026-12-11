//ff:func feature=stml type=test control=sequence
//ff:what sitemapNavs — 사이트맵의 블록, 사이트맵 없으면 nil
package stml

import "testing"

func TestSitemapNavs(t *testing.T) {
	nav := &SitemapNav{}
	if got := sitemapNavs(&Site{Sitemap: &Sitemap{Navs: []*SitemapNav{nav}}}); len(got) != 1 || got[0] != nav {
		t.Errorf("got %v", got)
	}
	if sitemapNavs(&Site{}) != nil {
		t.Error("no sitemap: want nil")
	}
}
