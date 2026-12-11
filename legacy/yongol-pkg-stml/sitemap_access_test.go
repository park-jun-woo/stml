//ff:func feature=stml type=test control=sequence
//ff:what sitemapAccess — 사이트맵이 없으면 빈 표, 있으면 블록마다 블록 접근을 물려주며 페이지별 접근
package stml

import "testing"

func TestSitemapAccess(t *testing.T) {
	if got := sitemapAccess(&Site{}); got == nil || len(got) != 0 {
		t.Errorf("no sitemap: got %v", got)
	}
	guest := &Access{Kind: "guest"}
	mfa := &Access{Kind: "pending", Purpose: "mfa"}
	site := &Site{Sitemap: &Sitemap{Navs: []*SitemapNav{
		{Access: guest, Items: []*SitemapItem{{Page: &Ref{Name: "login"}}, {Page: &Ref{Name: "verify"}, Access: mfa}}},
		{Items: []*SitemapItem{{Page: &Ref{Name: "home"}}}},
	}}}
	got := sitemapAccess(site)
	if len(got) != 2 || got["login"] != guest || got["verify"] != mfa {
		t.Errorf("got %v", got)
	}
}
