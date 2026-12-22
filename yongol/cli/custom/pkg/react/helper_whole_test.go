//ff:func feature=react type=test-helper control=sequence
//ff:what whole — 시험용 맨 참조 꼴 블록(data-out='ctx["k"]')
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// whole builds a bare-reference block.
func whole(path ...string) *stml.Block {
	return &stml.Block{Whole: &stml.CtxRef{Path: path}}
}
