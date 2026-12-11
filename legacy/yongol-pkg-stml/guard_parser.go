//ff:type feature=stml type=model
//ff:what guardParser — 조건식 재귀 하강 파서 상태(토큰, 현재 위치, 값 안 위치 → 원문 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// guardParser holds the tokens of one guard and the read position. at maps
// a byte offset in the value to its source position, so every reference in
// the tree carries where it was written.
type guardParser struct {
	toks []guardToken
	pos  int
	at   func(off int) diagnostic.Pos
}
