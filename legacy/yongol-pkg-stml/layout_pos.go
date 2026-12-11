//ff:func feature=stml type=util control=sequence
//ff:what layoutPos — 레이아웃 뿌리 요소 위치(없으면 파일 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// layoutPos returns where l's first element starts, or the file.
func layoutPos(l *Layout) diagnostic.Pos {
	if len(l.Elements) > 0 {
		return l.Elements[0].Pos
	}
	return diagnostic.Pos{File: l.File}
}
