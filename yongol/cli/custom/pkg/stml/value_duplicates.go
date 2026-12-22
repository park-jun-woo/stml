//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what valueDuplicates — 중첩 객체·배열 값 안의 같은 이름을 찾는다
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// valueDuplicates runs entryDuplicates on the objects inside v.
func valueDuplicates(v Value) []diagnostic.Diagnostic {
	diags := entryDuplicates(v.Object)
	for _, x := range v.Array {
		diags = append(diags, valueDuplicates(x)...)
	}
	return diags
}
