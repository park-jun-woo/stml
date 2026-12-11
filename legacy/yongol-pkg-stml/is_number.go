//ff:func feature=stml type=util control=sequence
//ff:what isNumber — 부호 있는 정수 글자인가
package stml

import "regexp"

var numberRe = regexp.MustCompile(`^-?[0-9]+$`)

// isNumber reports whether s is an integer, optionally negative.
func isNumber(s string) bool {
	return numberRe.MatchString(s)
}
