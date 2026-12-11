//ff:func feature=stml type=util control=sequence
//ff:what joinText — 글자 두 조각을 공백 하나로 잇는다(빈 쪽은 그대로)
package stml

// joinText joins two text runs with one space. An empty run adds nothing,
// so no double or trailing space appears.
func joinText(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " " + b
}
