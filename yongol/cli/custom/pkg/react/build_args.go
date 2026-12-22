//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.buildArgs — fetch·action의 in 블록을 op 인자로 나눈다(매개변수 이름 → path·query, 나머지 → 본문, 맨 참조 → 본문 전체)
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// buildArgs sorts the in block of el into path, query and body arguments.
// mode is argFetch or argAction; trig is the action's event key.
func (v *view) buildArgs(el *stml.Element, op Op, mode argMode, trig string) (opArgs, error) {
	var args opArgs
	if el.In == nil {
		return args, nil
	}
	if el.In.Whole != nil {
		return v.wholeArgs(el, op, mode, trig)
	}
	for _, e := range el.In.Entries {
		if err := v.placeArg(&args, op, trig, e); err != nil {
			return args, err
		}
	}
	if len(args.body) > 0 && !op.HasBody {
		return args, fmt.Errorf("%s: %s takes no request body, but data-in passes %s", v.component, el.Name, args.body[0])
	}
	return args, nil
}
