//ff:func feature=stml type=parser control=sequence
//ff:what applyPlace — 페이지 뿌리에 쓰지 않은 레이아웃·접근·역할을 사이트맵 값으로 채운다
package stml

// applyPlace fills the page values its root does not write from the
// sitemap.
func applyPlace(p *Page, pl place) {
	var attrs []Attr
	if p.Root != nil {
		attrs = p.Root.Attrs
	}
	if _, ok := attrOf(attrs, "data-layout"); !ok {
		p.Layout = pl.Layout
	}
	if _, ok := attrOf(attrs, "data-access"); !ok {
		p.Access = pl.Access
	}
	if _, ok := attrOf(attrs, "data-roles"); !ok {
		p.Roles = pl.Roles
	}
}
