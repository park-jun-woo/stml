//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.firstReady — 남은 요소 중 읽는 응답 키의 요소가 모두 끝난 첫 요소의 자리(-1: 없음)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// firstReady returns the index of the first element whose dependencies are
// all done, or -1.
func (v *view) firstReady(pending []*stml.Element, done map[*stml.Element]bool) int {
	for i, el := range pending {
		ready := true
		for _, dep := range v.elementDeps(el) {
			ready = ready && done[dep]
		}
		if ready {
			return i
		}
	}
	return -1
}
