//ff:type feature=stml type=model
//ff:what SitemapBlock — 사이트맵 블록 하나(<nav data-sitemap>: 레이아웃, 접근, 역할, 진입 여부, 항목)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// SitemapBlock is one <nav data-sitemap> block.
type SitemapBlock struct {
	Pos    diagnostic.Pos
	Layout string   // data-layout; "" when absent
	Access string   // data-access; "" when absent
	Roles  []string // data-roles
	Entry  bool     // data-entry: the block of pages reached before sign-in
	Items  []*SitemapItem
}
