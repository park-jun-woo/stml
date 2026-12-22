//ff:func feature=react type=generator control=selection
//ff:what view.hookCode — 요소 하나의 훅 줄(fetch → useQuery, action → useMutation)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// hookCode writes the hook of one fetch or action.
func (v *view) hookCode(el *stml.Element) (string, error) {
	if el.Kind == stml.KindFetch {
		return v.fetchHook(el)
	}
	return v.actionHook(el)
}
