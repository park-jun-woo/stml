//ff:func feature=stml type=test control=sequence
//ff:what itemPage — data-page의 페이지, 그룹·없는 페이지는 nil
package stml

import "testing"

func TestItemPage(t *testing.T) {
	p := &Page{Name: "home"}
	site := &Site{Pages: []*Page{p}}
	if itemPage(site, &SitemapItem{Page: &Ref{Name: "home"}}) != p {
		t.Error("home: want the page")
	}
	if itemPage(site, &SitemapItem{Page: &Ref{Name: "ghost"}}) != nil || itemPage(site, &SitemapItem{Label: "g"}) != nil {
		t.Error("ghost or group: want nil")
	}
}
