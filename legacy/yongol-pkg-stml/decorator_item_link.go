//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.itemLink — 사이트맵 <li>의 외부 링크 <a href>를 읽는다(글자는 이름이 비었을 때 이름)
package stml

// itemLink reads the external link of a sitemap <li>. The link text is the
// label when the <li> has none. Attributes other than href are reported.
func (d *decorator) itemLink(it *SitemapItem, a *Element) {
	for _, at := range a.Attrs {
		if at.Name != "href" {
			d.foreign("a", at)
			continue
		}
		it.Href = d.ref(at, func(v string) bool { return v != "" }, "a URL")
	}
	if it.Href == nil {
		d.report(a.Pos, CodeStructure, "a sitemap <a> needs href", "Use data-page for a page of this site, <a href> for an external URL")
	}
	if it.Label == "" {
		it.Label = textOf(a)
	}
}
