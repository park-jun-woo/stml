//ff:func feature=react type=generator control=sequence
//ff:what view.fixedSlot — 예약 키 읽기(route·query·current-claim·carry·env 마디)를 컴포넌트 맨 위 Slot 상수로 끌어올리고 그 이름을 준다
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// fixedSlot returns the hoisted Slot constant of a reserved-key read,
// declaring it on first use.
func (v *view) fixedSlot(ref *stml.CtxRef) (string, error) {
	if len(ref.Path) != 2 {
		return "", fmt.Errorf("%s: ctx[%q] must pick one field", v.component, ref.Path[0])
	}
	id := ref.Path[0] + "\x00" + ref.Path[1]
	if name, ok := v.fixedVar[id]; ok {
		return name, nil
	}
	base, init, err := v.fixedInitOf(ref.Path[0], ref.Path[1])
	if err != nil {
		return "", err
	}
	name := v.names.take(base)
	v.fixedVar[id] = name
	v.fixedInit = append(v.fixedInit, "  const "+name+" = "+init+";\n")
	return name, nil
}
