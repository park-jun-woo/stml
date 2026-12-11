//ff:func feature=stml type=parser control=selection
//ff:what lexGuardStep — i 위치의 토큰 하나를 읽는다(공백은 EOF 종류로 건너뜀)
package stml

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// lexGuardStep reads one token at byte offset i and returns it with the
// offset to continue from. Whitespace yields a tokEOF token the caller
// skips.
func lexGuardStep(s string, i int) (guardToken, int, error) {
	r, size := utf8.DecodeRuneInString(s[i:])
	switch {
	case unicode.IsSpace(r):
		return guardToken{kind: tokEOF}, i + size, nil
	case r == '\'' || r == '"':
		return lexGuardString(s, i)
	case strings.ContainsRune("&|!()=<>.", r):
		return lexGuardSymbol(s, i)
	case isGuardIdentRune(r):
		return lexGuardIdent(s, i)
	default:
		return guardToken{}, 0, &guardError{off: i, msg: fmt.Sprintf("unexpected character %q", r)}
	}
}
