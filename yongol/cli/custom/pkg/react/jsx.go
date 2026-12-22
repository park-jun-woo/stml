//ff:func feature=react type=generator control=selection
//ff:what view.jsx — 요소 하나를 JSX로(outlet → <Outlet />, 컴포넌트 → <Pascal …/>, 나머지 → 태그와 className)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// jsx writes el and its children at the given indent depth.
func (v *view) jsx(el *stml.Element, depth int) (string, error) {
	pad := strings.Repeat("  ", depth)
	switch el.Kind {
	case stml.KindOutlet:
		v.imp.add("react-router", "Outlet")
		return pad + "<Outlet />\n", nil
	case stml.KindComponent:
		return v.componentJSX(el, depth)
	}
	open := el.Tag
	if len(el.Class) > 0 {
		open += " className=" + jsString(strings.Join(el.Class, " "))
	}
	return v.wrapJSX(open, el.Tag, el.Children, depth)
}
