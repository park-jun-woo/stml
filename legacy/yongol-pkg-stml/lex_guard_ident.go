//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what lexGuardIdent — 이름·열거 값·숫자 토큰 하나를 읽는다
package stml

import "unicode/utf8"

// lexGuardIdent reads a name, enum literal or number starting at i.
func lexGuardIdent(s string, i int) (guardToken, int, error) {
	j := i
	for j < len(s) {
		r, size := utf8.DecodeRuneInString(s[j:])
		if !isGuardIdentRune(r) {
			break
		}
		j += size
	}
	return guardToken{kind: tokIdent, text: s[i:j], off: i}, j, nil
}
