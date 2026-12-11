//ff:func feature=stml type=util control=sequence
//ff:what routeParts — 경로를 마디 목록으로("/"는 빈 목록)
package stml

import "strings"

// routeParts splits a path or pattern into its segments; "/" has none.
func routeParts(s string) []string {
	s = strings.Trim(s, "/")
	if s == "" {
		return nil
	}
	return strings.Split(s, "/")
}
