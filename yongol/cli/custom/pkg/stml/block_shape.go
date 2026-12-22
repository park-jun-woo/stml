//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what blockShape — 읽은 블록의 꼴 검사: 맨 참조를 받는 자리인지, 항목 값 꼴(out은 참조만, in은 깊이 규칙), 같은 이름·겹치는 경로
package stml

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// blockShape checks a parsed block against the element that carries it:
// a bare reference only where the kind takes one, data-out values are ctx
// references, data-in values keep TANGDOWN's nesting depth, no name twice and
// (data-out) no path written twice or inside another.
func blockShape(kind Kind, out bool, attr string, b *Block) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	if b.Whole != nil && !bareAllowed(kind, out) {
		diags = append(diags, parseDiag(b.Pos, CodeBlockShape, fmt.Sprintf("%s on this element takes {name: ...}, not a bare ctx reference", attr), "A bare reference is data-out of a fetch or action, or data-in of an action naming an event key"))
	}
	for _, e := range b.Entries {
		diags = append(diags, entryShape(out, attr, e)...)
	}
	diags = append(diags, entryDuplicates(b.Entries)...)
	if out {
		diags = append(diags, outOverlaps(blockRefs(b))...)
	}
	return diags
}
