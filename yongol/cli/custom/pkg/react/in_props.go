//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.inProps — 컴포넌트 in 항목마다 prop={Slot식} 속성
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// inProps writes one prop={slot} attribute per in entry.
func (v *view) inProps(el *stml.Element) ([]string, error) {
	if el.In == nil {
		return nil, nil
	}
	if el.In.Whole != nil {
		return nil, fmt.Errorf("%s: component %s takes props as {name: value}, not a bare ctx reference", v.component, el.Name)
	}
	out := make([]string, 0, len(el.In.Entries))
	for _, e := range el.In.Entries {
		s, err := v.slotValue(e.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, propName(e.Name)+"={"+s+"}")
	}
	return out, nil
}
