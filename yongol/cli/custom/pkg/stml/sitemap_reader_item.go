//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what sitemapReader.item — 내용 한 칸을 <li> 항목으로 읽는다(속성, 라벨, 링크, 하위 목록)
package stml

import "strings"

// item reads k as an <li> item: its attributes, its label text, an
// optional <a href> and an optional <ul> of sub-items.
func (r *sitemapReader) item(k htmlKid) *SitemapItem {
	if k.Node == nil || k.Node.Tag != "li" {
		r.misplaced(k, "<ul> holds <li> items")
		return nil
	}
	n := k.Node
	r.attrs(n, liAttrs)
	it := &SitemapItem{Pos: n.Pos, Page: attrValue(n.Attrs, "data-page"), Icon: attrValue(n.Attrs, "data-icon"), Access: attrValue(n.Attrs, "data-access"), Roles: splitItems(attrValue(n.Attrs, "data-roles"), ",")}
	page, _ := attrOf(n.Attrs, "data-page")
	it.PagePos = page.ValuePos
	_, it.Index = attrOf(n.Attrs, "data-index")
	it.Menu = attrValue(n.Attrs, "data-menu") != "false"
	var label []string
	for _, kid := range n.Kids {
		label = append(label, r.itemKid(it, kid)...)
	}
	it.Label = strings.Join(strings.Fields(strings.Join(label, " ")), " ")
	return it
}
