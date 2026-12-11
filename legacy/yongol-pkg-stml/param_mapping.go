//ff:type feature=stml type=model
//ff:what paramMapping — 대상 경로 마디를 채우는 짝 목록 하나(대상 페이지, 짝, 위치, route.* 허용 여부)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// paramMapping is one list of bindings that fills the segments of a target
// page's route: data-link-params, data-redirect-params, or a sitemap
// group's data-link-params.
type paramMapping struct {
	Attr        string // attribute name, for messages
	Target      *Page
	Binds       []Binding
	Pos         diagnostic.Pos // where to report a segment left unmapped
	RouteSource bool           // route.* sources are allowed (false in layouts and the sitemap)
}
