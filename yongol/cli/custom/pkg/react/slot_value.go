//ff:func feature=react type=generator control=selection
//ff:what view.slotValue — in 블록 값 하나를 prop Slot 식으로(참조, literal(리터럴), group({…}), list(…))
package react

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// slotValue returns the Slot expression of one in-block value (a prop).
func (v *view) slotValue(val stml.Value) (string, error) {
	const rt = "../stml/runtime"
	switch val.Kind {
	case stml.ValueRef:
		return v.refSlot(val.Ref)
	case stml.ValueLiteral:
		v.imp.add(rt, "literal")
		return "literal(" + val.Literal + ")", nil
	case stml.ValueObject:
		parts, err := v.slotEntries(val.Object)
		v.imp.add(rt, "group")
		return "group({ " + strings.Join(parts, ", ") + " })", err
	case stml.ValueArray:
		parts, err := v.slotItems(val.Array)
		v.imp.add(rt, "list")
		return "list(" + strings.Join(parts, ", ") + ")", err
	}
	return "", fmt.Errorf("%s: unknown value kind %d", v.component, val.Kind)
}
