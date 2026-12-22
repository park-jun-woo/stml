//ff:func feature=stml type=util control=sequence
//ff:what treeBuilder.pos — 바이트 위치를 파일·줄·바이트 열 위치로 바꾼다
package stml

import (
	"sort"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// pos converts a byte offset of the source into a 1-based line and byte
// column.
func (b *treeBuilder) pos(off int) diagnostic.Pos {
	line := sort.Search(len(b.lines), func(i int) bool { return b.lines[i] > off })
	return diagnostic.Pos{File: b.file, Line: line, Col: off - b.lines[line-1] + 1}
}
