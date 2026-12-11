//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.classes — class 값을 공백으로 나눠 위치와 함께 모델에 남기고, 컴포넌트 클래스 이름이 아닌 토큰을 진단한다
package stml

import (
	"fmt"
	"strings"
)

// classes reads class="…": every whitespace-separated token is kept in
// el.Classes with its position. A token that cannot name a component class
// of style.css (utility, arbitrary value, variant) is reported instead.
// Whether the class is declared is a cross check (STML ↔ style).
func (d *decorator) classes(el *Element, a Attr) {
	off := 0
	for _, tok := range strings.Fields(a.Value) {
		off += strings.Index(a.Value[off:], tok)
		pos := posIn(a, off)
		off += len(tok)
		if msg := classProblem(tok); msg != "" {
			d.report(pos, CodeValue, fmt.Sprintf("class %q is %s", tok, msg), "STML names component classes declared in style.css @layer components (e.g. btn-primary); put utilities in their @apply")
			continue
		}
		el.Classes = append(el.Classes, Ref{Name: tok, Pos: pos})
	}
}
