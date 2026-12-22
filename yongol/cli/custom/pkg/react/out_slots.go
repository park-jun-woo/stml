//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.outSlots — fetch·action이 쓰는 응답 키마다 slot 상수 줄(읽히는 키만, 예약 키 쓰기는 onSuccess가 맡음)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// outSlots declares one Slot constant per response key el writes and some
// element reads: slotOf(hook, (d) => d["field"], waiting).
func (v *view) outSlots(el *stml.Element, hook, waiting string) string {
	var b strings.Builder
	for _, w := range outWrites(el.Out) {
		key := w.Value.Ref.Path[0]
		if isReserved(key) || v.responses[key] != el || !v.isRead(key) {
			continue
		}
		name := v.names.take(camel(key))
		v.slotVar[key] = name
		pick := "d"
		if w.Name != "" {
			pick = "d[" + jsString(w.Name) + "]"
		}
		tail := ""
		if waiting != "" {
			tail = ", " + waiting
		}
		b.WriteString("  const " + name + " = slotOf(" + hook + ", (d) => " + pick + tail + ");\n")
	}
	if b.Len() > 0 {
		v.imp.add("../stml/runtime", "slotOf")
	}
	return b.String()
}
