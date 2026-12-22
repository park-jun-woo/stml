//ff:func feature=stml type=util control=iteration dimension=1
//ff:what fieldRefs — 공백으로 나눈 이름 목록 속성 값을 위치가 붙은 Ref 목록으로
package stml

import "strings"

// fieldRefs splits a space-separated attribute value into names with their
// positions.
func fieldRefs(a Attr) []Ref {
	var refs []Ref
	off := 0
	for _, f := range strings.Fields(a.Value) {
		i := off + strings.Index(a.Value[off:], f)
		refs = append(refs, Ref{Name: f, Pos: offsetPos(a.ValuePos, a.Value, i)})
		off = i + len(f)
	}
	return refs
}
