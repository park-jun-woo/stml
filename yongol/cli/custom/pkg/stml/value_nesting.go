//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what valueNesting — in 블록 값의 중첩 깊이 규칙(블록=1단, 2단은 객체·배열 모두, 3단은 배열 안 객체만, 더 깊으면 안 됨)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// valueNesting checks TANGDOWN's nesting rule on a data-in value at depth
// (the block is depth 1, an entry's value depth 2): any object or array at
// depth 2, only an object that is an array element at depth 3, nothing
// deeper.
func valueNesting(v Value, depth int, inArray bool) []diagnostic.Diagnostic {
	if v.Kind != ValueObject && v.Kind != ValueArray {
		return nil
	}
	if depth != 2 && (depth != 3 || !inArray || v.Kind != ValueObject) {
		return []diagnostic.Diagnostic{parseDiag(v.Pos, CodeBlockShape, fmt.Sprintf("value nested too deep (depth %d)", depth), "Nest an object or array once inside the block, and objects once more inside an array; pass larger values from ctx")}
	}
	var diags []diagnostic.Diagnostic
	for _, e := range v.Object {
		diags = append(diags, valueNesting(e.Value, depth+1, false)...)
	}
	for _, x := range v.Array {
		diags = append(diags, valueNesting(x, depth+1, true)...)
	}
	return diags
}
