//ff:func feature=react type=generator control=selection
//ff:what view.recordWriter — 쓰기 하나를 응답 키나 이벤트 키로 기록한다(예약 키·두 단 경로는 건너뜀)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// recordWriter files one write under responses or events.
func (v *view) recordWriter(el *stml.Element, w stml.Entry) {
	key := w.Value.Ref.Path[0]
	if isReserved(key) || len(w.Value.Ref.Path) != 1 {
		return
	}
	if el.Kind == stml.KindComponent {
		if _, seen := v.events[key]; !seen {
			v.events[key] = eventSource{Element: el, Event: w.Name}
		}
		return
	}
	if _, seen := v.responses[key]; !seen {
		v.responses[key] = el
	}
}
