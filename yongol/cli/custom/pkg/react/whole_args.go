//ff:func feature=react type=generator control=selection
//ff:what view.wholeArgs — 맨 참조 data-in(action만): 이벤트 값 전체를 요청 본문으로. 본문 없는 op면 값은 보내지 않고 실행 계기로만
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// wholeArgs handles data-in='ctx["k"]': the whole event value is the
// request body, or, for an op without a body, only what runs the action.
func (v *view) wholeArgs(el *stml.Element, op Op, mode argMode, trig string) (opArgs, error) {
	var args opArgs
	switch {
	case mode != argAction:
		return args, fmt.Errorf("%s: only an action takes a bare data-in (%s)", v.component, el.Name)
	case !op.HasBody:
		return args, nil
	}
	expr, err := v.argRef(el.In.Whole, trig, true)
	args.whole = expr
	return args, err
}
