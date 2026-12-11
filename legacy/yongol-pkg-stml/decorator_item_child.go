//ff:func feature=stml type=parser control=selection
//ff:what decorator.itemChild — 사이트맵 <li> 내용 한 칸(글자 이름, <a href>, 하위 <ul>)을 읽는다
package stml

// itemChild folds one content item of a sitemap <li> into it and returns
// whether a nested list has been read. Direct text is the label; one
// <a href> is the external link; one <ul> holds the children and, when it
// carries the dynamic vocabulary, the dynamic menu group. A second link or
// list, and any other element, is reported.
func (d *decorator) itemChild(it *SitemapItem, c Child, seenList bool) bool {
	switch {
	case c.Element == nil:
		it.Label = joinText(it.Label, c.Text)
	case c.Element.Tag == "a" && it.Href == nil:
		d.itemLink(it, c.Element)
	case c.Element.Tag == "ul" && !seenList:
		it.Group = d.sitemapGroup(c.Element)
		it.Children = d.sitemapList(c)
		return true
	default:
		d.report(c.Pos, CodeStructure, "a sitemap <li> holds its label, at most one <a href> and at most one <ul>", "Remove the extra element")
	}
	return seenList
}
