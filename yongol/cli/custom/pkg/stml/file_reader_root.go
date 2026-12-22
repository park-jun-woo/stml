//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what fileReader.root — 원문을 트리로 읽고 뿌리 요소 하나를 고른다(맨 위 글자, 뿌리 없음, 둘째 뿌리는 진단)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// root parses src and returns its single root element; nil when the file
// has none. Text at the top level and a second root are reported.
func (r *fileReader) root(src []byte) *htmlNode {
	kids, diags := parseTree(r.file, src)
	r.diags = append(r.diags, diags...)
	var roots []*htmlNode
	for _, k := range kids {
		if k.Node == nil {
			r.report(k.Pos, CodeText, fmt.Sprintf("text %q outside the root element", k.Text), "Remove it; words are drawn by components")
			continue
		}
		roots = append(roots, k.Node)
	}
	if len(roots) == 0 {
		r.report(diagnostic.Pos{File: r.file, Line: 1, Col: 1}, CodeStructure, "the file has no root element", "Write one root element, e.g. <main></main>")
		return nil
	}
	for _, extra := range roots[1:] {
		r.report(extra.Pos, CodeStructure, fmt.Sprintf("second root element <%s>: a file has exactly one", extra.Tag), "Move it inside the first root element")
	}
	return roots[0]
}
