//ff:func feature=stml type=parser control=selection
//ff:what decorator.itemAttr — 사이트맵 <li> 속성 하나(data-page, index, menu, icon, roles, crumb-field, access)를 읽는다
package stml

// itemAttr reads one attribute of a sitemap <li>.
func (d *decorator) itemAttr(it *SitemapItem, a Attr) {
	switch a.Name {
	case "data-page":
		it.Page = d.ref(a, isPageName, whatPage)
	case "data-index":
		it.Index = d.marker(a)
	case "data-menu":
		it.Menu = d.menu(a)
	case "data-icon":
		it.Icon = d.ref(a, isKebab, "a kebab-case icon name")
	case "data-roles":
		it.Roles = d.refs(a, ",", isRole, "a role")
	case "data-crumb-field":
		it.CrumbField = d.ref(a, isFieldPath, whatField)
	case "data-access":
		it.Access = d.access(a)
	default:
		d.foreign("li", a)
	}
}
