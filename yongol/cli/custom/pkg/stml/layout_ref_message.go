//ff:func feature=stml type=util control=sequence
//ff:what layoutRefMessage — 없는 레이아웃 진단 문구
package stml

// layoutRefMessage says that layout names no layout file.
func layoutRefMessage(layout string) string {
	return "data-layout names " + layout + ", which is no layouts/" + layout + ".html"
}
