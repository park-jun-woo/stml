//ff:type feature=react type=model
//ff:what routeGroup — 같은 레이아웃·접근·역할을 쓰는 페이지 묶음(라우터의 가드 경로 하나)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// routeGroup is the pages sharing one layout, access and role list. The
// router puts one guard route (and one layout route) above them.
type routeGroup struct {
	Layout string
	Access string
	Roles  []string
	Pages  []*stml.Page
}
