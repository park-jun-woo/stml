//ff:func feature=react type=generator control=selection
//ff:what view.placeArg — in 항목 하나를 경로·쿼리 매개변수나 본문 항목으로 넣는다(선택 쿼리 매개변수만 need 없이, route·query 값은 매개변수 형으로)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// placeArg writes one in entry into args. Every value but an optional query
// parameter must be there: need() throws when it is not (a fetch's enabled
// flag waits for the same values, see needsValue).
func (v *view) placeArg(args *opArgs, op Op, trig string, e stml.Entry) error {
	p := findParam(op, e.Name)
	needed := needsValue(p)
	expr, err := v.argValue(e.Value, trig, needed)
	if err != nil {
		return err
	}
	line := tsKey(e.Name) + ": " + typedArg(expr, e.Value, p, needed)
	switch {
	case p == nil:
		args.body = append(args.body, line)
	case p.In == "path":
		args.path = append(args.path, line)
	default:
		args.query = append(args.query, line)
	}
	return nil
}
