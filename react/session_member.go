//ff:func feature=react type=generator control=selection
//ff:what view.sessionMember — ctx["session"]["필드"] 쓰기가 access·refresh 중 무엇인가(Auth.TokenField·RefreshField와 대조)
package react

import "fmt"

// sessionMember maps a ctx["session"] field to the saveSession member.
func (v *view) sessionMember(path []string) (string, error) {
	field := ""
	if len(path) == 2 {
		field = path[1]
	}
	switch {
	case field != "" && field == v.in.Auth.TokenField:
		return "access", nil
	case field != "" && field == v.in.Auth.RefreshField:
		return "refresh", nil
	}
	return "", fmt.Errorf("%s: ctx[\"session\"][%q] is neither the token field %q nor the refresh field %q", v.component, field, v.in.Auth.TokenField, v.in.Auth.RefreshField)
}
