//ff:func feature=stml type=parser control=sequence
//ff:what ParsePage — 페이지 HTML 바이트를 Page와 parse 진단으로 읽는다
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// ParsePage reads one page file. The returned Page holds whatever could be
// read even when diagnostics are returned; callers must not check or
// generate from it in that case.
func ParsePage(file string, src []byte) (*Page, []diagnostic.Diagnostic) {
	top, diags := parseTree(file, src)
	d := &decorator{kind: kindPage}
	page := &Page{Name: fileName(file), File: file, Elements: d.roots(file, top)}
	diags = append(append(diags, d.diags...), nameDiag(file, fileName(file))...)
	diagnostic.Sort(diags)
	return page, diags
}
