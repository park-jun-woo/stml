//ff:func feature=stml type=util control=sequence
//ff:what rootPos — 페이지 뿌리 요소 위치(뿌리가 없으면 파일 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// rootPos returns where p's root element starts, or the file.
func rootPos(p *Page) diagnostic.Pos {
	if r := p.Root(); r != nil {
		return r.Pos
	}
	return diagnostic.Pos{File: p.File}
}
