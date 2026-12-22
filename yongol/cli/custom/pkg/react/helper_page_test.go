//ff:func feature=react type=test-helper control=sequence
//ff:what page — 시험용 페이지(이름, 경로, 레이아웃, 접근, 역할, 뿌리)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// page builds a page whose elements are its root tree.
func page(name, route, layout, access string, roles []string, root *stml.Element) *stml.Page {
	return &stml.Page{Name: name, Route: route, Layout: layout, Access: access, Roles: roles, Root: root, Elements: flatten(root)}
}
