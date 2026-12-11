//ff:func feature=stml type=util control=sequence
//ff:what posIn — 속성 값 안 바이트 위치의 원문 위치(줄바꿈을 따라간다)
package stml

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// posIn returns the source position of byte off of a's value. Line breaks
// inside the value are followed; character references are counted as
// their decoded text, so the column after one is approximate.
func posIn(a Attr, off int) diagnostic.Pos {
	before := a.Value[:off]
	nl := strings.LastIndexByte(before, '\n')
	if nl < 0 {
		return diagnostic.Pos{File: a.ValuePos.File, Line: a.ValuePos.Line, Col: a.ValuePos.Col + off}
	}
	return diagnostic.Pos{File: a.ValuePos.File, Line: a.ValuePos.Line + strings.Count(before, "\n"), Col: off - nl}
}
