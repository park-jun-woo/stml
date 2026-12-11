//ff:func feature=stml type=util control=iteration dimension=1
//ff:what inheritAccess — 사이트맵 항목 트리에 접근 선언을 물려주며 페이지별로 기록한다
package stml

// inheritAccess walks items giving each the nearest declared access and
// records it per page in out.
func inheritAccess(items []*SitemapItem, inherited *Access, out map[string]*Access) {
	for _, it := range items {
		acc := inherited
		if it.Access != nil {
			acc = it.Access
		}
		if it.Page != nil && acc != nil {
			out[it.Page.Name] = acc
		}
		inheritAccess(it.Children, acc, out)
	}
}
