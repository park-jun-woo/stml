//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what sitemapReader.link — 항목의 <a href>를 읽는다(주소와 라벨 글자, 안의 요소는 진단)
package stml

import "fmt"

// link reads an item's <a href>: its URL and its label text. It holds
// text only.
func (r *sitemapReader) link(n *htmlNode) (string, []string) {
	r.attrs(n, aAttrs)
	href, ok := attrOf(n.Attrs, "href")
	if !ok {
		r.report(n.Pos, CodeStructure, "<a> in sitemap.html has no href", `Write <a href="https://...">label</a>`)
	}
	var label []string
	for _, k := range n.Kids {
		if k.Node != nil {
			r.report(k.Pos, CodeStructure, fmt.Sprintf("<%s> inside <a>: a link holds its label text only", k.Node.Tag), "Keep only the label text")
			continue
		}
		label = append(label, k.Text)
	}
	return href.Value, label
}
