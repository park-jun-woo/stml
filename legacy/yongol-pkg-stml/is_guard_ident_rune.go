//ff:func feature=stml type=util control=sequence
//ff:what isGuardIdentRune — 이름·열거 값·숫자에 쓸 수 있는 글자인가(글자, 숫자, _, -)
package stml

import "unicode"

// isGuardIdentRune reports whether r may appear in a name, enum literal or
// number.
func isGuardIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-'
}
