//ff:func feature=react type=generator control=selection
//ff:what view.argValue — in 블록 값 하나를 op 인자 식으로(리터럴 그대로, 참조 → 값(.data 또는 이벤트 값), 객체·배열은 안으로)
package react

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// argValue writes one in-block value as a raw argument. trig is the event
// key of the action being built ("" for a fetch); wrap puts need() around
// every reference.
func (v *view) argValue(val stml.Value, trig string, wrap bool) (string, error) {
	switch val.Kind {
	case stml.ValueRef:
		return v.argRef(val.Ref, trig, wrap)
	case stml.ValueLiteral:
		return val.Literal, nil
	case stml.ValueObject:
		parts, err := v.argEntries(val.Object, trig, wrap)
		return "{ " + strings.Join(parts, ", ") + " }", err
	case stml.ValueArray:
		parts, err := v.argItems(val.Array, trig, wrap)
		return "[" + strings.Join(parts, ", ") + "]", err
	}
	return "", fmt.Errorf("%s: unknown value kind %d", v.component, val.Kind)
}
