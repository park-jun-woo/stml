//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what fileReader.readClass — class 토큰을 읽고 컴포넌트 클래스 이름이 아닌 토큰을 진단한다
package stml

import (
	"fmt"
	"strings"
)

// readClass reads the class tokens. Each must be able to name a component
// class of style.css (classProblem); whether style.css declares it is
// yongol's cross check.
func (r *fileReader) readClass(el *Element, a Attr) {
	el.Class = strings.Fields(a.Value)
	el.ClassPos = a.ValuePos
	for _, tok := range el.Class {
		if why := classProblem(tok); why != "" {
			r.report(a.ValuePos, CodeValue, fmt.Sprintf("class %q is %s", tok, why), "Name a component class of style.css (@layer components)")
		}
	}
}
