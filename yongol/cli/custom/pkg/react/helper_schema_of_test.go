//ff:func feature=react type=test-helper control=selection
//ff:what schemaOf — 시험용 스칼라·$ref·배열 스키마("string", "#Post", "[]#Post")
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// schemaOf builds "string" (a scalar), "#Post" (a $ref) or "[]#Post" (an
// array of the rest).
func schemaOf(t string) *stml.Schema {
	switch {
	case strings.HasPrefix(t, "[]"):
		return &stml.Schema{Type: "array", Items: schemaOf(t[2:])}
	case strings.HasPrefix(t, "#"):
		return &stml.Schema{Ref: "#/components/schemas/" + t[1:]}
	}
	return &stml.Schema{Type: t}
}
