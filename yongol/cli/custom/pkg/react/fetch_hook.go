//ff:func feature=react type=generator control=sequence
//ff:what view.fetchHook — fetch 하나를 useQuery(queryKey [op, 인자], queryFn call, enabled)와 응답 slot 상수로
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// fetchHook writes the useQuery call of a fetch and its slot constants.
func (v *view) fetchHook(el *stml.Element) (string, error) {
	op, err := v.opOf(el)
	if err != nil {
		return "", err
	}
	args, err := v.buildArgs(el, op, argFetch, "")
	if err != nil {
		return "", err
	}
	key, enabled, waiting, err := v.fetchKey(el, op)
	if err != nil {
		return "", err
	}
	v.imp.add("@tanstack/react-query", "useQuery")
	v.imp.add("../api/client", "api")
	v.imp.add("../api/client", "call")
	var b strings.Builder
	b.WriteString("useQuery({\n")
	b.WriteString("    queryKey: " + key + ",\n")
	b.WriteString("    queryFn: () => " + callExpr(op, args) + ",\n")
	if enabled != "" {
		b.WriteString("    enabled: " + enabled + ",\n")
	}
	b.WriteString("  });\n")
	hook := v.names.take(camel(el.Name) + "Query")
	slots := v.outSlots(el, hook, waiting)
	if slots == "" {
		return "  " + b.String(), nil
	}
	v.hookVar[el] = hook
	return "  const " + hook + " = " + b.String() + slots, nil
}
