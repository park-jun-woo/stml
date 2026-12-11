//ff:func feature=stml type=parser control=sequence
//ff:what decorator.guard — 조건식 값을 구문 트리로 읽는다(문법 오류는 그 자리에 STP-007)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// guard parses a's value as a condition. A syntax error is reported; the
// Guard is still returned with a nil Expr so the attribute stays visible.
// The diagnostic points at the byte of the value the error is about.
func (d *decorator) guard(a Attr) *Guard {
	expr, err := parseGuard(a.Value, func(off int) diagnostic.Pos { return posIn(a, off) })
	if err != nil {
		d.report(posIn(a, guardErrorOff(err)), CodeValue, fmt.Sprintf("%s %q is not a condition: %s", a.Name, a.Value, err), "Conditions are comparisons, lifecycles and && || ! ( ); see RULES.md \"조건식\"")
	}
	return &Guard{Raw: a.Value, Pos: a.ValuePos, Expr: expr}
}
