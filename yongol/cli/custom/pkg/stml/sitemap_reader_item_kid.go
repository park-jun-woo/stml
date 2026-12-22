//ff:func feature=stml type=parser control=selection
//ff:what sitemapReader.itemKid — <li> 내용 한 칸: 글자는 라벨, <a href>는 링크와 라벨, <ul>은 하위 항목, 그 밖은 진단
package stml

// itemKid reads one item of an <li>'s content into it and returns the
// label text it adds.
func (r *sitemapReader) itemKid(it *SitemapItem, k htmlKid) []string {
	switch {
	case k.Node == nil:
		return []string{k.Text}
	case k.Node.Tag == "a" && it.Href == "":
		href, label := r.link(k.Node)
		it.Href = href
		return label
	case k.Node.Tag == "ul":
		it.Children = append(it.Children, r.list(k, "")...)
		return nil
	}
	r.misplaced(k, "<li> holds its label, one <a href> and a <ul> of sub-items")
	return nil
}
