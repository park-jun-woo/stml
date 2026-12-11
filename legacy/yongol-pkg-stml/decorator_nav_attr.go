//ff:func feature=stml type=parser control=selection
//ff:what decorator.navAttr — <nav data-sitemap> 속성 하나(data-sitemap, data-layout, data-entry, data-access)를 읽는다
package stml

// navAttr reads one attribute of a sitemap nav block.
func (d *decorator) navAttr(nav *SitemapNav, a Attr) {
	switch a.Name {
	case "data-sitemap":
		d.marker(a)
	case "data-layout":
		nav.Layout = d.ref(a, isPageName, "a layout name")
	case "data-entry":
		nav.Entry = d.marker(a)
	case "data-access":
		nav.Access = d.access(a)
	default:
		d.foreign("nav", a)
	}
}
