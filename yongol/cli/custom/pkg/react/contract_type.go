//ff:func feature=react type=generator control=iteration dimension=1
//ff:what contractType — 계약 하나의 <Pascal>Props 형(prop → Slot<T>, 이벤트 → on<Camel>?, links·menu·onLogout·children은 계약 이름과 겹치지 않을 때만)
package react

import (
	"slices"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// contractType writes "export type <Pascal>Props = {...};" for a contract.
// A member the generator adds (links, menu, onLogout, children) is left out
// when a prop or event of the contract already has its name.
func contractType(c *stml.Contract, use *typeUse) string {
	var b strings.Builder
	taken := map[string]bool{}
	b.WriteString("export type " + pascal(c.Name) + "Props = {\n")
	for _, name := range orderedNames(c.Props, c.PropOrder) {
		use.slot = true
		mark := "?"
		if slices.Contains(c.Required, name) {
			mark = ""
		}
		taken[propName(name)] = true
		b.WriteString("  " + tsKey(propName(name)) + mark + ": Slot<" + schemaType(c.Props[name], use) + ">;\n")
	}
	for _, name := range orderedNames(c.Events, c.EventOrder) {
		taken[eventProp(name)] = true
		b.WriteString("  " + eventProp(name) + "?: (value: " + schemaType(c.Events[name], use) + ") => void;\n")
	}
	b.WriteString(builtinMembers(taken, use))
	b.WriteString("};\n")
	return b.String()
}
