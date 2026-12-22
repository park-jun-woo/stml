//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.eventProps — 컴포넌트 out 쓰기마다 이벤트 콜백 prop(query 쓰기 → setSearchParams, 이벤트 키 → 그 action mutate)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// eventProps writes one callback per event the component writes. An event
// key no action reads needs no callback.
func (v *view) eventProps(el *stml.Element) []string {
	var out []string
	for _, w := range outWrites(el.Out) {
		path := w.Value.Ref.Path
		if path[0] == stml.KeyQuery && len(path) == 2 {
			out = append(out, eventProp(w.Name)+"={"+v.queryWrite(el, w.Name, path[1])+"}")
			continue
		}
		action, ok := v.actionOf[path[0]]
		if !ok || v.events[path[0]].Element != el {
			continue
		}
		out = append(out, eventProp(w.Name)+"={(v) => "+v.hookVar[action]+".mutate(v)}")
	}
	return out
}
