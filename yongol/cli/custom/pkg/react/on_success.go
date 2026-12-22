//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.onSuccess — action 성공 뒤 할 일 줄들: 세션 저장 → 캐시 무효화 → 이동(carry는 state로)
package react

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// onSuccess writes the onSuccess option of an action ("" when it has none).
func (v *view) onSuccess(el *stml.Element) (string, error) {
	session, carry, err := v.reservedWrites(el)
	if err != nil {
		return "", err
	}
	var lines []string
	if len(session) > 0 {
		v.imp.add("../stml/runtime", "saveSession")
		lines = append(lines, "saveSession({ "+strings.Join(session, ", ")+" });")
	}
	for _, ref := range el.Invalidates {
		v.useQueryClient = true
		lines = append(lines, "void queryClient.invalidateQueries({ queryKey: ["+jsString(ref.Name)+"] });")
	}
	if len(carry) > 0 && el.Redirect == nil {
		return "", fmt.Errorf("%s: %s writes ctx[\"carry\"] without data-redirect", v.component, el.Name)
	}
	if el.Redirect != nil {
		nav, err := v.redirectLine(el.Redirect.Name, carry)
		if err != nil {
			return "", err
		}
		lines = append(lines, nav)
	}
	if len(lines) == 0 {
		return "", nil
	}
	arg := "()"
	if len(session) > 0 || len(carry) > 0 {
		arg = "(d)"
	}
	return "    onSuccess: " + arg + " => {\n      " + strings.Join(lines, "\n      ") + "\n    },\n", nil
}
