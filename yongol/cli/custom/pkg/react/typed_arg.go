//ff:func feature=react type=generator control=selection
//ff:what typedArg — route·query 글자 값을 매개변수 OA 형으로(integer·number → Number(…), boolean → === "true"; 값이 없을 수 있으면 undefined 유지)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// typedArg converts expr, a route or query value (always a string), to the
// parameter's OA type. needed says expr is already need(...)-wrapped;
// otherwise undefined stays undefined.
func typedArg(expr string, val stml.Value, p *Param, needed bool) string {
	if p == nil || val.Kind != stml.ValueRef {
		return expr
	}
	if key := val.Ref.Path[0]; key != stml.KeyRoute && key != stml.KeyQuery {
		return expr
	}
	conv := ""
	switch p.Type {
	case "integer", "number":
		conv = "Number(" + expr + ")"
	case "boolean":
		conv = expr + " === \"true\""
	default:
		return expr
	}
	if needed {
		return conv
	}
	return "(" + expr + " === undefined ? undefined : " + conv + ")"
}
