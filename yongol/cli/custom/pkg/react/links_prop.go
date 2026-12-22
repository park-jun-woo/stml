//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.linksProp — data-link 페이지들을 links={{ "이름": "경로" }} 속성으로("" = 없음)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// linksProp writes links={{ "page": "/route" }} for data-link; the route is
// given as declared (a component fills its :Param parts).
func (v *view) linksProp(el *stml.Element) string {
	if len(el.Links) == 0 {
		return ""
	}
	parts := make([]string, 0, len(el.Links))
	for _, ref := range el.Links {
		route := "/" + ref.Name
		if p := pageByName(v.in.Site, ref.Name); p != nil {
			route = p.Route
		}
		parts = append(parts, jsString(ref.Name)+": "+jsString(route))
	}
	return "links={{ " + strings.Join(parts, ", ") + " }}"
}
