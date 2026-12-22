//ff:func feature=stml type=accessor control=sequence
//ff:what scope.pos — 범위 파일의 뿌리 요소 위치(뿌리가 없으면 파일)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// pos returns the position of the scope's root element.
func (s *scope) pos() diagnostic.Pos {
	if s.Page != nil {
		return pagePos(s.Page)
	}
	if s.Layout.Root == nil {
		return diagnostic.Pos{File: s.Layout.File}
	}
	return s.Layout.Root.Pos
}
