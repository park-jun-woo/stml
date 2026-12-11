//ff:func feature=stml type=parser control=sequence
//ff:what parseSitemapFile — sitemap.html을 읽어 ParseSitemap하고 진단을 이어 붙인다
package stml

import (
	"os"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// parseSitemapFile reads and parses the sitemap at path, appending
// diagnostics to diags.
func parseSitemapFile(path string, diags []diagnostic.Diagnostic) (*Sitemap, []diagnostic.Diagnostic) {
	src, err := os.ReadFile(path)
	if err != nil {
		return &Sitemap{File: path}, append(diags, readDiag(path, err))
	}
	sm, more := ParseSitemap(path, src)
	return sm, append(diags, more...)
}
