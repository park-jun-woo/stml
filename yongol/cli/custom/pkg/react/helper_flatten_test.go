//ff:func feature=react type=test-helper control=iteration dimension=1
//ff:what flatten — 시험용 요소 트리를 문서 순서 목록으로(뿌리 먼저)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// flatten lists root and its descendants in document order.
func flatten(root *stml.Element) []*stml.Element {
	out := []*stml.Element{root}
	for _, c := range root.Children {
		out = append(out, flatten(c)...)
	}
	return out
}
