//ff:func feature=react type=generator control=sequence
//ff:what view.opOf — fetch·action 요소의 op(Ops에 없으면 오류)
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// opOf returns the operation el calls.
func (v *view) opOf(el *stml.Element) (Op, error) {
	op, ok := v.in.Ops[el.Name]
	if !ok {
		return op, fmt.Errorf("%s: op %s is not in Ops", v.component, el.Name)
	}
	return op, nil
}
