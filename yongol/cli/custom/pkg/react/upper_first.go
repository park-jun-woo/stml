//ff:func feature=react type=util control=sequence
//ff:what upperFirst — 첫 글자를 대문자로
package react

import (
	"unicode"
	"unicode/utf8"
)

// upperFirst upper-cases the first rune of s.
func upperFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
