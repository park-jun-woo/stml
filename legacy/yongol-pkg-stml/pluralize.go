//ff:func feature=stml type=util control=iteration dimension=1
//ff:what pluralize — 영어 복수형을 단순 규칙으로(s, sh, ch, x, z → es)
package stml

import "strings"

// pluralize adds "es" after s, sh, ch, x, z and "s" otherwise, the legacy
// route derivation rule.
func pluralize(s string) string {
	for _, suf := range []string{"s", "sh", "ch", "x", "z"} {
		if strings.HasSuffix(s, suf) {
			return s + "es"
		}
	}
	return s + "s"
}
