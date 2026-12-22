//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what sitemapReader.list — 내용 한 칸을 <ul> 목록으로 읽어 항목들을 돌려준다(다른 것은 진단)
package stml

// list reads k as a <ul> of items; where says what the enclosing element
// holds, for the diagnostic when k is something else.
func (r *sitemapReader) list(k htmlKid, where string) []*SitemapItem {
	if k.Node == nil || k.Node.Tag != "ul" {
		r.misplaced(k, where)
		return nil
	}
	r.attrs(k.Node, nil)
	var items []*SitemapItem
	for _, kid := range k.Node.Kids {
		if it := r.item(kid); it != nil {
			items = append(items, it)
		}
	}
	return items
}
