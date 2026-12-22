//ff:func feature=react type=generator control=sequence
//ff:what view.logoutHandler — data-logout op의 onLogout 처리 함수(op 호출 → 실패해도 세션 지움 → 캐시 비움 → 진입 화면으로). 이름을 준다
package react

import (
	"fmt"
	"slices"
)

// logoutHandler declares (once per op) the handler data-logout passes as
// onLogout and returns its name. The session ends even when the call fails.
func (v *view) logoutHandler(opName string) (string, error) {
	if name, ok := v.logoutVar[opName]; ok {
		return name, nil
	}
	op, ok := v.in.Ops[opName]
	if !ok {
		return "", fmt.Errorf("%s: data-logout op %s is not in Ops", v.component, opName)
	}
	var args opArgs
	field := v.in.Auth.RefreshField
	if field != "" && slices.Contains(op.BodyFields, field) {
		v.imp.add("../stml/runtime", "refreshToken")
		args.body = []string{tsKey(field) + ": refreshToken() ?? \"\""}
	} else if op.HasBody {
		args.whole = "{}"
	}
	name := v.names.take(camel(opName) + "Handler")
	v.logoutVar[opName] = name
	v.useQueryClient = true
	v.useNavigate = true
	v.imp.add("../api/client", "api")
	v.imp.add("../api/client", "call")
	v.imp.add("../stml/runtime", "clearSession")
	v.logouts = append(v.logouts, "  const "+name+" = () => {\n"+
		"    void "+callExpr(op, args)+"\n"+
		"      .catch(() => undefined)\n"+
		"      .finally(() => {\n"+
		"        clearSession();\n"+
		"        queryClient.clear();\n"+
		"        void navigate("+jsString(entryRoute(v.in.Site))+", { replace: true });\n"+
		"      });\n"+
		"  };\n")
	return name, nil
}
