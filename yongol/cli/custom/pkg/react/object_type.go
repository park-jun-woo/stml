//ff:func feature=react type=generator control=iteration dimension=1
//ff:what objectType — object 스키마를 TS 객체 형으로(쓴 순서, required 아니면 ?; 속성 없으면 Record<string, unknown>)
package react

import (
	"slices"
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// objectType writes an object schema as a TypeScript object type.
func objectType(s *stml.Schema, use *typeUse) string {
	if len(s.Properties) == 0 {
		return "Record<string, unknown>"
	}
	parts := make([]string, 0, len(s.Properties))
	for _, name := range schemaOrder(s) {
		mark := "?"
		if slices.Contains(s.Required, name) {
			mark = ""
		}
		parts = append(parts, tsKey(name)+mark+": "+schemaType(s.Properties[name], use))
	}
	return "{ " + strings.Join(parts, "; ") + " }"
}
