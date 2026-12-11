//ff:type feature=stml type=model
//ff:what SitemapNav — <nav data-sitemap> 블록 하나(레이아웃, 공개 진입, 접근, 항목 트리)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// SitemapNav is one <nav data-sitemap> block.
type SitemapNav struct {
	Pos    diagnostic.Pos
	Layout *Ref    // data-layout: default layout of the block's pages
	Entry  bool    // data-entry: every page of the block is a reachability root
	Access *Access // data-access: default access of the block's pages
	Items  []*SitemapItem
}
