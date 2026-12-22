//ff:func feature=react type=util control=iteration dimension=1
//ff:what eventProp — 이벤트 콜백 prop 이름: on + '-'·'_'로 나눈 조각마다 첫 글자 대문자(revoke-session → onRevokeSession)
package react

import "strings"

// eventProp is the callback prop of an event (GRAMMAR §11).
func eventProp(event string) string {
	var b strings.Builder
	b.WriteString("on")
	for _, part := range strings.FieldsFunc(event, func(r rune) bool { return r == '-' || r == '_' }) {
		b.WriteString(upperFirst(part))
	}
	return b.String()
}
