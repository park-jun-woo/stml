//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.wrapJSX — 여는 태그 내용과 자식들로 JSX 한 덩이(자식 없으면 <x />)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// wrapJSX writes <open>children</tag>, or <open /> without children.
func (v *view) wrapJSX(open, tag string, children []*stml.Element, depth int) (string, error) {
	pad := strings.Repeat("  ", depth)
	if len(children) == 0 {
		return pad + "<" + open + " />\n", nil
	}
	var b strings.Builder
	b.WriteString(pad + "<" + open + ">\n")
	for _, child := range children {
		s, err := v.jsx(child, depth+1)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	b.WriteString(pad + "</" + tag + ">\n")
	return b.String(), nil
}
