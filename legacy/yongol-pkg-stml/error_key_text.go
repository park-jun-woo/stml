//ff:func feature=stml type=util control=sequence
//ff:what errorKeyText — 오류 경우 키("*", "409:", "409:code")를 사람이 읽는 꼴로
package stml

import "strings"

// errorKeyText renders an error case key for messages.
func errorKeyText(k string) string {
	if k == "*" {
		return "catch-all (valueless data-on-error)"
	}
	return strings.TrimSuffix(k, ":")
}
