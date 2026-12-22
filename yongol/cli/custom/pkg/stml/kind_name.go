//ff:func feature=stml type=util control=sequence
//ff:what kindName — 요소 종류를 TANGDOWN에 넘길 때 쓰는 표기
package stml

func kindName(kind Kind) string {
	return map[Kind]string{KindLayout: "layout", KindFetch: "fetch", KindAction: "action", KindComponent: "component", KindOutlet: "outlet"}[kind]
}
