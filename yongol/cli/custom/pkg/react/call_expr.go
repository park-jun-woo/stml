//ff:func feature=react type=generator control=sequence
//ff:what callExpr — op 호출 식 call(() => api.METHOD("path", { params, body })[, true])
package react

import "strings"

// callExpr writes the call of op with args; public ops skip the refresh.
func callExpr(op Op, args opArgs) string {
	var init []string
	var params []string
	if len(args.path) > 0 {
		params = append(params, "path: { "+strings.Join(args.path, ", ")+" }")
	}
	if len(args.query) > 0 {
		params = append(params, "query: { "+strings.Join(args.query, ", ")+" }")
	}
	if len(params) > 0 {
		init = append(init, "params: { "+strings.Join(params, ", ")+" }")
	}
	if args.whole != "" {
		init = append(init, "body: "+args.whole)
	} else if len(args.body) > 0 {
		init = append(init, "body: { "+strings.Join(args.body, ", ")+" }")
	}
	send := "api." + op.Method + "(" + jsString(op.Path)
	if len(init) > 0 {
		send += ", { " + strings.Join(init, ", ") + " }"
	}
	send += ")"
	public := ""
	if op.Public {
		public = ", true"
	}
	return "call(() => " + send + public + ")"
}
