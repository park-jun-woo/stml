//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.sitemapNav — 사이트맵 최상위 내용 하나를 <nav data-sitemap> 블록으로 읽는다(아니면 진단)
package stml

// sitemapNav reads one top-level item of the sitemap as a nav block. Text,
// other elements and a <nav> without data-sitemap are reported and yield
// nil.
func (d *decorator) sitemapNav(c Child) *SitemapNav {
	el := c.Element
	if el == nil || el.Tag != "nav" || !hasAttr(el, "data-sitemap") {
		d.report(c.Pos, CodeStructure, "the sitemap holds only <nav data-sitemap> blocks at the top level", "Wrap the tree in <nav data-sitemap>")
		return nil
	}
	nav := &SitemapNav{Pos: el.Pos}
	for _, a := range el.Attrs {
		d.navAttr(nav, a)
	}
	for _, ch := range el.Children {
		nav.Items = append(nav.Items, d.sitemapList(ch)...)
	}
	return nav
}
