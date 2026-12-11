//ff:func feature=react type=generator control=sequence
//ff:what view.redirectLine — data-redirect 이동 줄 navigate("경로"[, { state: {carry} }]). 경로 마디가 있는 페이지는 오류
package react

import (
	"fmt"
	"strings"
)

// redirectLine writes the navigate call of data-redirect="page".
func (v *view) redirectLine(page string, carry []string) (string, error) {
	p := pageByName(v.in.Site, page)
	if p == nil {
		return "", fmt.Errorf("%s: data-redirect page %q does not exist", v.component, page)
	}
	if strings.Contains(p.Route, ":") {
		return "", fmt.Errorf("%s: data-redirect page %q has route parameters (%s)", v.component, page, p.Route)
	}
	v.useNavigate = true
	if len(carry) == 0 {
		return "void navigate(" + jsString(p.Route) + ");", nil
	}
	return "void navigate(" + jsString(p.Route) + ", { state: { " + strings.Join(carry, ", ") + " } });", nil
}
