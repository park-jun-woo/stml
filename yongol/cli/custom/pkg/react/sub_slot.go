//ff:func feature=react type=generator control=selection
//ff:what view.subSlot — slot 상수 이름과 참조로 Slot 식(두 단 참조면 sub(name, "field"))
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// subSlot returns name, or sub(name, "field") for a two-key reference.
func (v *view) subSlot(name string, ref *stml.CtxRef) string {
	if len(ref.Path) < 2 {
		return name
	}
	v.imp.add("../stml/runtime", "sub")
	return "sub(" + name + ", " + jsString(ref.Path[1]) + ")"
}
