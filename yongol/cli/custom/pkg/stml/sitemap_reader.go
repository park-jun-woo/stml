//ff:type feature=stml type=model
//ff:what sitemapReader — sitemap.html을 블록·항목으로 읽는 상태(파일, 진단)
package stml

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// sitemapReader reads the tree of sitemap.html into blocks and items.
type sitemapReader struct {
	file  string
	diags []diagnostic.Diagnostic
}
