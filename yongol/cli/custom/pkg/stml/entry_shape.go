//ff:func feature=stml type=parser control=sequence
//ff:what entryShape — 블록 항목 하나의 값 꼴: out은 ctx 참조만, in은 중첩 깊이 규칙
package stml

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// entryShape checks the value of one top-level entry: a data-out value is
// a ctx reference (it names where the result is written); a data-in value
// keeps the nesting depth.
func entryShape(out bool, attr string, e Entry) []diagnostic.Diagnostic {
	if !out {
		return valueNesting(e.Value, 2, false)
	}
	if e.Value.Kind != ValueRef {
		return []diagnostic.Diagnostic{parseDiag(e.Value.Pos, CodeBlockShape, fmt.Sprintf("%s value of %s is not a ctx reference: data-out says where each result is written", attr, e.Name), fmt.Sprintf(`Write %s: ctx["key"]`, e.Name))}
	}
	return nil
}
