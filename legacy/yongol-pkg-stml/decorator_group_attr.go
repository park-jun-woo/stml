//ff:func feature=stml type=parser control=selection
//ff:what decorator.groupAttr — 동적 메뉴 그룹 <ul> 속성 하나를 읽는다
package stml

// groupAttr reads one attribute of a dynamic menu group's <ul>.
func (d *decorator) groupAttr(g *SitemapGroup, a Attr) {
	switch a.Name {
	case "data-fetch":
		g.Fetch = d.ref(a, isOpName, whatOp)
	case "data-each":
		g.Each = d.ref(a, isFieldPath, whatField)
	case "data-link":
		g.Link = d.ref(a, isPageName, whatPage)
	case "data-link-params":
		g.LinkParams = d.bindings(a, linkParamsSpec)
	case "data-label-field":
		g.LabelField = d.ref(a, isFieldPath, whatField)
	default:
		d.foreign("ul", a)
	}
}
