//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what contractReader.checkContract — 계약 전체 규칙: required는 props에 있는 이름
package stml

import (
	"fmt"
	"slices"
)

// checkContract reports a required name that is no prop. An event may
// carry any value; an event an action sends as its body is an object
// (STV-049).
func (r *contractReader) checkContract(c *Contract) {
	for _, name := range c.Required {
		if !slices.Contains(c.PropOrder, name) {
			r.diags = append(r.diags, parseDiag(diagnosticFile(r.file), CodeContractSchema, fmt.Sprintf("required prop %q is not in props", name), "List it under props or drop it from required"))
		}
	}
}
