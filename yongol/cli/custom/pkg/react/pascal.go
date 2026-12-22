//ff:func feature=react type=util control=iteration dimension=1
//ff:what pascal — 이름을 PascalCase로(post-view → PostView, 404 → X404). 숫자로 시작하면 앞에 X
package react

import "strings"

// pascal joins the words of name with upper-cased first letters. A result
// that would start with a digit gets an "X" in front so it stays an
// identifier.
func pascal(name string) string {
	var b strings.Builder
	for _, w := range splitWords(name) {
		b.WriteString(upperFirst(w))
	}
	out := b.String()
	if out == "" || (out[0] >= '0' && out[0] <= '9') {
		out = "X" + out
	}
	return out
}
