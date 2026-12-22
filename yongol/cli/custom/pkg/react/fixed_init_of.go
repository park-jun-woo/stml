//ff:func feature=react type=generator control=selection
//ff:what view.fixedInitOf — 예약 키 마디 하나의 상수 이름 바탕과 초기식(useParams, useSearchParams, useClaims, location.state, import.meta.env)
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// fixedInitOf returns the name base and the Slot expression of one reserved
// read, and notes the hook it needs.
func (v *view) fixedInitOf(key, field string) (string, string, error) {
	const rt = "../stml/runtime"
	switch key {
	case stml.KeyRoute:
		if v.layout {
			return "", "", fmt.Errorf("%s: a layout cannot read ctx[\"route\"]", v.component)
		}
		v.useParams = true
		v.imp.add(rt, "literal")
		return "route" + pascal(field), "literal(params[" + jsString(field) + "])", nil
	case stml.KeyQuery:
		v.useSearch = true
		v.imp.add(rt, "literal")
		return "query" + pascal(field), "literal(searchParams.get(" + jsString(field) + ") ?? undefined)", nil
	case stml.KeyCurrentClaim:
		v.useClaims = true
		v.imp.add(rt, "opaque")
		return "claim" + pascal(field), "opaque(claims[" + jsString(field) + "])", nil
	case stml.KeyCarry:
		v.useLocation = true
		v.imp.add(rt, "opaque")
		v.imp.add(rt, "carryOf")
		return "carry" + pascal(field), "opaque(carryOf(location.state, " + jsString(field) + "))", nil
	case stml.KeyEnv:
		return v.envInit(field)
	}
	return "", "", fmt.Errorf("%s: ctx[%q] cannot be read", v.component, key)
}
