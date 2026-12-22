//ff:func feature=react type=util control=iteration dimension=1
//ff:what blockRefs — 블록 하나가 담은 ctx 참조 전부(맨 참조 꼴 또는 항목 값 속, 쓴 순서)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// blockRefs lists every ctx reference in a block, in written order.
func blockRefs(b *stml.Block) []*stml.CtxRef {
	if b == nil {
		return nil
	}
	if b.Whole != nil {
		return []*stml.CtxRef{b.Whole}
	}
	var out []*stml.CtxRef
	for _, e := range b.Entries {
		out = valueRefs(e.Value, out)
	}
	return out
}
