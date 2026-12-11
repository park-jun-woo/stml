//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.sitemapItem — 사이트맵 <li> 하나를 속성·이름·외부 링크·하위 목록과 함께 읽는다
package stml

// sitemapItem reads one sitemap <li>: its attributes, its direct text as
// the label, and its content (an external <a href>, a nested <ul>).
func (d *decorator) sitemapItem(li *Element) *SitemapItem {
	it := &SitemapItem{Pos: li.Pos, Menu: true, Attrs: li.Attrs}
	for _, a := range li.Attrs {
		d.itemAttr(it, a)
	}
	var seenList bool
	for _, c := range li.Children {
		seenList = d.itemChild(it, c, seenList)
	}
	return it
}
