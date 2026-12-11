//ff:func feature=stml type=parser control=sequence
//ff:what ParseLayout — 레이아웃 HTML 바이트를 Layout과 parse 진단으로 읽는다
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// ParseLayout reads one layout file (frontend/layouts/<name>.html).
func ParseLayout(file string, src []byte) (*Layout, []diagnostic.Diagnostic) {
	top, diags := parseTree(file, src)
	d := &decorator{kind: kindLayout}
	layout := &Layout{Name: fileName(file), File: file, Elements: d.roots(file, top)}
	diags = append(append(diags, d.diags...), nameDiag(file, fileName(file))...)
	diagnostic.Sort(diags)
	return layout, diags
}
