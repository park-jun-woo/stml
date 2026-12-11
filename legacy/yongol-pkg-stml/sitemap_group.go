//ff:type feature=stml type=model
//ff:what SitemapGroup — 동적 메뉴 그룹(중첩 <ul>의 data-fetch·each·link·link-params·label-field)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// SitemapGroup is the dynamic menu group a group <li>'s nested <ul>
// declares: one menu entry per row of a list response ("my buildings").
type SitemapGroup struct {
	Pos        diagnostic.Pos
	Fetch      *Ref
	Each       *Ref
	Link       *Ref
	LinkParams []Binding
	LabelField *Ref
}
