//ff:type feature=stml type=model
//ff:what Guard — 조건식 하나(원문, 위치, 구문 트리)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Guard is a condition attribute (data-state, data-enabled-when,
// data-outcome) parsed into an expression tree. Expr is nil only when the
// text failed to parse; the parser reported that as STP-007.
type Guard struct {
	Raw  string
	Pos  diagnostic.Pos // first byte of the value
	Expr *GuardExpr
}
