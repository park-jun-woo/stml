//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what sitemapReader.block — 맨 위 내용 한 칸을 <nav data-sitemap> 블록으로 읽는다(다른 것은 진단)
package stml

// block reads one top-level item of sitemap.html as a block.
func (r *sitemapReader) block(k htmlKid) *SitemapBlock {
	if k.Node == nil || k.Node.Tag != "nav" {
		r.misplaced(k, "the top level of sitemap.html holds <nav data-sitemap> blocks")
		return nil
	}
	n := k.Node
	if _, ok := attrOf(n.Attrs, "data-sitemap"); !ok {
		r.report(n.Pos, CodeStructure, "<nav> at the top of sitemap.html has no data-sitemap", "Write <nav data-sitemap>")
	}
	r.attrs(n, navAttrs)
	b := &SitemapBlock{Pos: n.Pos, Layout: attrValue(n.Attrs, "data-layout"), Access: attrValue(n.Attrs, "data-access"), Roles: splitItems(attrValue(n.Attrs, "data-roles"), ",")}
	_, b.Entry = attrOf(n.Attrs, "data-entry")
	for _, kid := range n.Kids {
		b.Items = append(b.Items, r.list(kid, "<nav data-sitemap> holds <ul> lists")...)
	}
	return b
}
