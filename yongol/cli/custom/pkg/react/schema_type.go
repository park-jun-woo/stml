//ff:func feature=react type=generator control=selection
//ff:what schemaType — 계약 스키마 하나를 TS 형으로($ref → components 스키마, object, array, enum, 스칼라, nullable → | null)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// schemaType writes the TypeScript type of a contract schema (GRAMMAR §11).
func schemaType(s *stml.Schema, use *typeUse) string {
	if s == nil {
		return "unknown"
	}
	var t string
	switch {
	case s.Ref != "":
		use.components = true
		t = "components[\"schemas\"][" + jsString(strings.TrimPrefix(s.Ref, "#/components/schemas/")) + "]"
	case len(s.Enum) > 0:
		t = enumType(s)
	case s.Type == "object":
		t = objectType(s, use)
	case s.Type == "array":
		t = "(" + schemaType(s.Items, use) + ")[]"
	default:
		t = scalarType(s.Type)
	}
	if s.Nullable {
		t = t + " | null"
	}
	return t
}
