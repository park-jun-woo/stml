//ff:func feature=react type=util control=iteration dimension=1
//ff:what quoteList — 글자 목록을 TS 배열 식으로(["a", "b"])
package react

import "strings"

// quoteList writes ss as a TS string array literal.
func quoteList(ss []string) string {
	quoted := make([]string, len(ss))
	for i, s := range ss {
		quoted[i] = jsString(s)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}
