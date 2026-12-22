//ff:func feature=react type=generator control=iteration dimension=2
//ff:what view.fetchGate — fetch가 기다리는 조건: enabled 식(꼭 있어야 하는 값마다 .data !== undefined)과 입력 pending 식
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// fetchGate returns the enabled expression (every needed value is there;
// "" = always) and the waiting expression (an input is pending; "" = none).
func (v *view) fetchGate(el *stml.Element, op Op) (string, string, error) {
	var enabled, waiting []string
	seenE, seenW := map[string]bool{}, map[string]bool{}
	for _, e := range el.In.Entries {
		need := needsValue(findParam(op, e.Name))
		for _, ref := range valueRefs(e.Value, nil) {
			slot, err := v.refSlot(ref)
			if err != nil {
				return "", "", err
			}
			if need && !seenE[slot] {
				seenE[slot] = true
				enabled = append(enabled, slot+".data !== undefined")
			}
			if !seenW[slot] {
				seenW[slot] = true
				waiting = append(waiting, slot+".pending")
			}
		}
	}
	return strings.Join(enabled, " && "), strings.Join(waiting, " || "), nil
}
