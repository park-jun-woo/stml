//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.sitemapList — <ul> 하나의 <li>들을 사이트맵 항목으로 읽는다(<ul> 아닌 것은 진단)
package stml

// sitemapList reads a <ul> of the sitemap tree into items. Anything that is
// not a <ul>, and anything inside it that is not an <li>, is reported.
func (d *decorator) sitemapList(c Child) []*SitemapItem {
	if c.Element == nil || c.Element.Tag != "ul" {
		d.report(c.Pos, CodeStructure, "a sitemap block or item holds only <ul> lists", "Put the entries in <ul><li>…</li></ul>")
		return nil
	}
	var items []*SitemapItem
	for _, ch := range c.Element.Children {
		if ch.Element == nil || ch.Element.Tag != "li" {
			d.report(ch.Pos, CodeStructure, "a sitemap <ul> holds only <li> entries", "Make it an <li>")
			continue
		}
		items = append(items, d.sitemapItem(ch.Element))
	}
	return items
}
