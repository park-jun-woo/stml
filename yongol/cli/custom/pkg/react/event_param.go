//ff:func feature=react type=util control=sequence
//ff:what eventParam — mutationFn 매개변수 이름: 이벤트 값을 보내면 e, 실행 계기로만 쓰면 _e(noUnusedParameters)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// eventParam names the mutationFn parameter. A bare data-in to an op
// without a body sends nothing, so the value goes unused.
func eventParam(el *stml.Element, op Op) string {
	if el.In != nil && el.In.Whole != nil && !op.HasBody {
		return "_e"
	}
	return "e"
}
