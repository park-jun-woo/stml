//ff:func feature=stml type=test control=sequence
//ff:what hasSitemapIndex — data-index 항목이 있을 때만 참
package stml

import "testing"

func TestHasSitemapIndex(t *testing.T) {
	with := &Site{Sitemap: &Sitemap{Navs: []*SitemapNav{{Items: []*SitemapItem{{Label: "g", Children: []*SitemapItem{{Index: true}}}}}}}}
	without := &Site{Sitemap: &Sitemap{Navs: []*SitemapNav{{Items: []*SitemapItem{{Label: "g"}}}}}}
	if !hasSitemapIndex(with) || hasSitemapIndex(without) || hasSitemapIndex(&Site{}) {
		t.Error("want true only with a data-index entry")
	}
}
