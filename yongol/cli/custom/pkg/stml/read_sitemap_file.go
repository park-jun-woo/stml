//ff:func feature=stml type=parser control=sequence
//ff:what readSitemapFile — sitemap.html을 읽어 사이트에 담는다
package stml

import (
	"os"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// readSitemapFile reads sitemap.html into site.Sitemap.
func readSitemapFile(site *Site, path string) []diagnostic.Diagnostic {
	src, err := os.ReadFile(path)
	if err != nil {
		return []diagnostic.Diagnostic{readDiag(path, err)}
	}
	sm, diags := readSitemap(path, src)
	site.Sitemap = sm
	return diags
}
