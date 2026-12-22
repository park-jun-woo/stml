//ff:func feature=contract type=util control=sequence
//ff:what contractReader.pos — YAML 노드 위치(글자 열)를 바이트 열 위치로
package stml

import (
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

// pos returns the position of n with a byte column.
func (r *contractReader) pos(n *yaml.Node) diagnostic.Pos {
	return diagnostic.Pos{File: r.file, Line: n.Line, Col: diagnostic.ByteCol(r.src, n.Line, n.Column)}
}
