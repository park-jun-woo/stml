//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what outOverlaps — out 블록이 같은 ctx 경로에 두 번, 또는 한 경로 안의 경로에 쓰면 진단한다
package stml

import (
	"fmt"
	"slices"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// outOverlaps reports a data-out path written twice or written inside
// another path of the same block (ctx["a"] and ctx["a"]["b"]): the second
// write would hide or tear the first.
func outOverlaps(refs []*CtxRef) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for i, r := range refs {
		j := slices.IndexFunc(refs[:i], func(q *CtxRef) bool { return pathsOverlap(q.Path, r.Path) })
		if j >= 0 {
			diags = append(diags, parseDiag(r.Pos, CodeBlockDuplicate, fmt.Sprintf("data-out writes ctx[%q] where it already writes ctx[%q]", strings.Join(r.Path, `"]["`), strings.Join(refs[j].Path, `"]["`)), "Write each result to its own key"))
		}
	}
	return diags
}
