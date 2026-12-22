//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.elementDeps — 요소가 읽는 응답 키를 쓰는 fetch·action 목록(자기 자신 제외)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// elementDeps lists the fetches and actions whose response keys el reads.
func (v *view) elementDeps(el *stml.Element) []*stml.Element {
	var out []*stml.Element
	for _, ref := range blockRefs(el.In) {
		if w, ok := v.responses[ref.Path[0]]; ok && w != el {
			out = append(out, w)
		}
	}
	return out
}
