//ff:func feature=stml type=util control=iteration dimension=1
//ff:what splitItems — 속성 값을 나눔표에 따라 항목으로 나눈다(없음: 값 하나, " ": 공백 목록, ",": 쉼표 목록)
package stml

import "strings"

// splitItems splits an attribute value by sep: "" keeps the value as its
// only item, " " splits at whitespace, "," at commas (items trimmed). A
// list with an empty item gives it, so the shape check fails on it.
func splitItems(v, sep string) []string {
	if sep == "" {
		return []string{v}
	}
	if sep == " " {
		return strings.Fields(v)
	}
	if strings.TrimSpace(v) == "" {
		return nil
	}
	items := strings.Split(v, sep)
	for i := range items {
		items[i] = strings.TrimSpace(items[i])
	}
	return items
}
