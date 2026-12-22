//ff:func feature=react type=generator control=selection
//ff:what view.refSlot — ctx 참조 하나를 Slot 식으로(예약 키 → 끌어올린 상수, 응답 키 → slot 상수나 sub(…), 이벤트 키는 action 밖에서 못 읽음)
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// refSlot returns the Slot expression a ctx reference reads.
func (v *view) refSlot(ref *stml.CtxRef) (string, error) {
	key := ref.Path[0]
	if isReserved(key) {
		return v.fixedSlot(ref)
	}
	if name, ok := v.slotVar[key]; ok {
		return v.subSlot(name, ref), nil
	}
	if _, ok := v.events[key]; ok {
		return "", fmt.Errorf("%s: event key ctx[%q] can only be read by the action it triggers", v.component, key)
	}
	return "", fmt.Errorf("%s: no element writes ctx[%q]", v.component, key)
}
