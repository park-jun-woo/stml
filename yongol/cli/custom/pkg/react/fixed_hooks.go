//ff:func feature=react type=generator control=sequence
//ff:what view.fixedHooks — 컴포넌트 맨 위 고정 훅 줄들(useParams, useSearchParams, useLocation, useClaims, useNavigate, useQueryClient, useMenu) — 쓰는 것만
package react

import "strings"

// fixedHooks writes the hook lines the view uses, in a fixed order, and
// adds their imports.
func (v *view) fixedHooks() string {
	const rr, rt = "react-router", "../stml/runtime"
	var b strings.Builder
	if v.useParams {
		v.imp.add(rr, "useParams")
		b.WriteString("  const params = useParams();\n")
	}
	if line := v.searchHook(); line != "" {
		v.imp.add(rr, "useSearchParams")
		b.WriteString(line)
	}
	if v.useLocation {
		v.imp.add(rr, "useLocation")
		b.WriteString("  const location = useLocation();\n")
	}
	if v.useClaims {
		v.imp.add(rt, "useClaims")
		b.WriteString("  const claims = useClaims();\n")
	}
	if v.useNavigate {
		v.imp.add(rr, "useNavigate")
		b.WriteString("  const navigate = useNavigate();\n")
	}
	if v.useQueryClient {
		v.imp.add("@tanstack/react-query", "useQueryClient")
		b.WriteString("  const queryClient = useQueryClient();\n")
	}
	if v.useMenu {
		v.imp.add(rt, "useMenu")
		v.imp.addType(rt, "MenuSource")
		b.WriteString("  const menu = useMenu(MENU);\n")
	}
	return b.String()
}
