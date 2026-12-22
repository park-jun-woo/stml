//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what entryDuplicates — 블록·중첩 객체 안에서 같은 이름이 두 번 나오면 진단한다(중첩 값까지)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// entryDuplicates reports a name written twice among entries, and does the
// same inside nested objects and arrays.
func entryDuplicates(entries []Entry) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	seen := map[string]bool{}
	for _, e := range entries {
		if seen[e.Name] {
			diags = append(diags, parseDiag(e.NamePos, CodeBlockDuplicate, fmt.Sprintf("%s is written twice in one block", e.Name), "Keep one "+e.Name))
		}
		seen[e.Name] = true
		diags = append(diags, valueDuplicates(e.Value)...)
	}
	return diags
}
