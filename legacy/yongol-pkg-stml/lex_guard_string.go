//ff:func feature=stml type=parser control=sequence
//ff:what lexGuardString — 따옴표 글자 상수 토큰 하나를 읽는다(닫히지 않으면 오류)
package stml

import "strings"

// lexGuardString reads a string literal starting at the quote at i.
func lexGuardString(s string, i int) (guardToken, int, error) {
	end := strings.IndexByte(s[i+1:], s[i])
	if end < 0 {
		return guardToken{}, 0, &guardError{off: i, msg: "unterminated string literal"}
	}
	return guardToken{kind: tokString, text: s[i+1 : i+1+end], off: i}, i + end + 2, nil
}
