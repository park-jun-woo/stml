//ff:func feature=react type=util control=sequence
//ff:what splitWords — 이름을 글자·숫자가 아닌 글자에서 나눈다(post-detail_v2 → post, detail, v2)
package react

import (
	"strings"
	"unicode"
)

// splitWords splits a name at every rune that is not a letter or digit.
func splitWords(name string) []string {
	return strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
