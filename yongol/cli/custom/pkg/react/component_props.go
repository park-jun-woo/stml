//ff:func feature=react type=generator control=sequence
//ff:what view.componentProps — 컴포넌트 JSX 속성들(in 항목 → Slot prop, 이벤트 → 콜백, links, menu, onLogout; 이름이 겹치면 오류)
package react

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// componentProps writes the JSX attributes of a component element.
func (v *view) componentProps(el *stml.Element) ([]string, error) {
	out, err := v.inProps(el)
	if err != nil {
		return nil, err
	}
	out = append(out, v.eventProps(el)...)
	if links := v.linksProp(el); links != "" {
		out = append(out, links)
	}
	if el.Nav {
		v.useMenu = true
		out = append(out, "menu={menu}")
	}
	if el.Logout != nil {
		handler, err := v.logoutHandler(el.Logout.Name)
		if err != nil {
			return nil, err
		}
		out = append(out, "onLogout={"+handler+"}")
	}
	if name := duplicateAttr(out); name != "" {
		return nil, fmt.Errorf("%s: %s gets prop %s twice (a contract prop or event has the name of what data-link, data-nav or data-logout passes)", v.component, el.Name, name)
	}
	return out, nil
}
