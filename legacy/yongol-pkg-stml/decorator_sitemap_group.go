//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.sitemapGroup — 중첩 <ul>의 동적 메뉴 그룹 어휘를 읽는다(없으면 nil)
package stml

// sitemapGroup reads the dynamic menu group vocabulary of a nested <ul>
// (data-fetch, data-each, data-link, data-link-params, data-label-field).
// A <ul> without any of it is a plain list and yields nil.
func (d *decorator) sitemapGroup(ul *Element) *SitemapGroup {
	g := &SitemapGroup{Pos: ul.Pos}
	for _, a := range ul.Attrs {
		d.groupAttr(g, a)
	}
	if g.Fetch == nil && g.Each == nil && g.Link == nil && g.LinkParams == nil && g.LabelField == nil {
		return nil
	}
	return g
}
