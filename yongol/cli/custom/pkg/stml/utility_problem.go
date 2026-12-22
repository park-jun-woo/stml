//ff:func feature=stml type=util control=iteration dimension=1
//ff:what utilityProblem — 이름이 Tailwind 유틸리티(값 없는 낱말 또는 유틸리티 이름공간 접두)인 까닭, 아니면 ""
package stml

import "strings"

// utilityProblem says why tok is a Tailwind utility: a bare utility word or
// a name in a utility namespace ("<prefix>-…"). "" otherwise.
func utilityProblem(tok string) string {
	if utilityWords[tok] {
		return "a Tailwind utility"
	}
	for _, p := range utilityPrefixes {
		if strings.HasPrefix(tok, p+"-") {
			return "in the Tailwind utility namespace " + p + "-*"
		}
	}
	return ""
}
