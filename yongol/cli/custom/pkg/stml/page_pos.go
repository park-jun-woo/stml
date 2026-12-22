//ff:func feature=stml type=util control=sequence
//ff:what pagePos — 페이지 뿌리 요소 위치(뿌리가 없으면 파일)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// pagePos returns the position of the page's root element.
func pagePos(p *Page) diagnostic.Pos {
	if p.Root == nil {
		return diagnostic.Pos{File: p.File}
	}
	return p.Root.Pos
}
