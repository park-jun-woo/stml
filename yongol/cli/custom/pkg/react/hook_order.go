//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.hookOrder — fetch·action 훅 순서: 읽는 응답 키를 쓰는 요소가 앞에, 나머지는 문서 순서. 고리면 오류
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// hookOrder orders the fetches and actions so that every slot constant is
// declared before an element reads it; ties keep document order.
func (v *view) hookOrder() ([]*stml.Element, error) {
	var pending []*stml.Element
	for _, el := range v.elements {
		if el.Kind == stml.KindFetch || el.Kind == stml.KindAction {
			pending = append(pending, el)
		}
	}
	done := map[*stml.Element]bool{}
	var out []*stml.Element
	for len(pending) > 0 {
		i := v.firstReady(pending, done)
		if i < 0 {
			return nil, fmt.Errorf("%s: ctx keys of %s %s form a cycle", v.component, pending[0].Tag, pending[0].Name)
		}
		done[pending[i]] = true
		out = append(out, pending[i])
		pending = append(pending[:i:i], pending[i+1:]...)
	}
	return out, nil
}
