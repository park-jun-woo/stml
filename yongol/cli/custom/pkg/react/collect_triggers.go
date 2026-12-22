//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.collectTriggers — action마다 읽는 이벤트 키(실행 계기)를 찾는다
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// collectTriggers finds the event key each action reads: the user action
// that runs it (Q8). The first event key read wins.
func (v *view) collectTriggers() {
	for _, el := range v.elements {
		if el.Kind != stml.KindAction {
			continue
		}
		for _, ref := range blockRefs(el.In) {
			v.linkTrigger(el, ref.Path[0])
		}
	}
}
