//ff:func feature=react type=generator control=sequence
//ff:what view.argRef — 참조 하나를 인자 값으로(계기 이벤트 키 → e / e["f"], 나머지 → Slot.data; wrap이면 need(…))
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// argRef writes the raw value a reference reads.
func (v *view) argRef(ref *stml.CtxRef, trig string, wrap bool) (string, error) {
	expr := ""
	if trig != "" && ref.Path[0] == trig {
		expr = "e"
		if len(ref.Path) == 2 {
			expr = "e[" + jsString(ref.Path[1]) + "]"
		}
	} else {
		slot, err := v.refSlot(ref)
		if err != nil {
			return "", err
		}
		expr = slot + ".data"
	}
	if !wrap {
		return expr, nil
	}
	v.imp.add("../stml/runtime", "need")
	return "need(" + expr + ")", nil
}
