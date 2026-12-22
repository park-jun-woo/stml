//ff:func feature=react type=generator control=sequence
//ff:what view.actionHook — action 하나를 useMutation(mutationFn: 이벤트 값 → call, onSuccess)과 응답 slot 상수로
package react

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// actionHook writes the useMutation of an action. Its trigger event calls
// mutate with the event value; nothing watches ctx keys (no useEffect).
func (v *view) actionHook(el *stml.Element) (string, error) {
	trig, ok := v.triggerOf[el]
	if !ok {
		return "", fmt.Errorf("%s: action %s reads no event key, so nothing runs it", v.component, el.Name)
	}
	op, err := v.opOf(el)
	if err != nil {
		return "", err
	}
	args, err := v.buildArgs(el, op, argAction, trig)
	if err != nil {
		return "", err
	}
	success, err := v.onSuccess(el)
	if err != nil {
		return "", err
	}
	src := v.events[trig]
	props := pascal(src.Element.Name) + "Props"
	v.imp.add("@tanstack/react-query", "useMutation")
	v.imp.add("../api/client", "api")
	v.imp.add("../api/client", "call")
	v.imp.addType("../stml/runtime", "EventValue")
	v.imp.addType("../stml/contracts", props)
	hook := v.names.take(camel(el.Name) + "Mutation")
	v.hookVar[el] = hook
	var b strings.Builder
	b.WriteString("  const " + hook + " = useMutation({\n")
	b.WriteString("    mutationFn: (" + eventParam(el, op) + ": EventValue<" + props + ", " + jsString(eventProp(src.Event)) + ">) => " + callExpr(op, args) + ",\n")
	b.WriteString(success)
	b.WriteString("  });\n")
	b.WriteString(v.outSlots(el, hook, ""))
	return b.String(), nil
}
