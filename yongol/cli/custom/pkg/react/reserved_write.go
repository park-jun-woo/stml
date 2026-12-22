//ff:func feature=react type=generator control=selection
//ff:what view.reservedWrite — action out 쓰기 하나: session이면 saveSession 항목, carry면 state 항목(나머지는 둘 다 "")
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// reservedWrite returns the saveSession member or the navigate state member
// of one out write of an action.
func (v *view) reservedWrite(el *stml.Element, w stml.Entry) (session, carry string, err error) {
	path := w.Value.Ref.Path
	pick := "d"
	if w.Name != "" {
		pick = "d[" + jsString(w.Name) + "]"
	}
	switch path[0] {
	case stml.KeySession:
		member, err := v.sessionMember(path)
		if err != nil {
			return "", "", err
		}
		return member + ": " + pick, "", nil
	case stml.KeyCarry:
		if len(path) != 2 {
			return "", "", fmt.Errorf("%s: %s must write one ctx[\"carry\"] field", v.component, el.Name)
		}
		return "", jsString(path[1]) + ": " + pick, nil
	}
	return "", "", nil
}
