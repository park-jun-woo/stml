//ff:func feature=react type=generator control=sequence
//ff:what view.componentJSX — 컴포넌트 요소를 <Pascal prop={slot} onEvent={…} links menu onLogout>자식</Pascal>로
package react

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// componentJSX writes a component element.
func (v *view) componentJSX(el *stml.Element, depth int) (string, error) {
	c := v.in.Site.Components[el.Name]
	if c == nil || c.TSX == "" {
		return "", fmt.Errorf("%s: component %s has no contract or no .tsx", v.component, el.Name)
	}
	name := pascal(el.Name)
	v.imp.add("../components/"+el.Name, name)
	props, err := v.componentProps(el)
	if err != nil {
		return "", err
	}
	open := strings.Join(append([]string{name}, props...), " ")
	return v.wrapJSX(open, name, el.Children, depth)
}
