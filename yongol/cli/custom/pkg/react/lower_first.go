//ff:func feature=react type=util control=sequence
//ff:what lowerFirst — 첫 글자를 소문자로(PostList → postList)
package react

import (
	"unicode"
	"unicode/utf8"
)

// lowerFirst lower-cases the first letter of s.
func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToLower(r)) + s[size:]
}
