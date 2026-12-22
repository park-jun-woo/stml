//ff:type feature=stml type=model
//ff:what Schema — 계약의 형 하나(JSON Schema 부분집합: type, $ref, properties, required, items, enum, nullable, format)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Schema is the JSON Schema subset a contract uses for prop and event types.
type Schema struct {
	Pos         diagnostic.Pos
	Type        string // string | integer | number | boolean | object | array; "" with Ref
	Ref         string // "#/components/schemas/<Name>"; "" when not a reference
	Properties  map[string]*Schema
	Order       []string // property names in written order
	Required    []string
	Items       *Schema
	Enum        []string // enum values as written (YAML scalars)
	Nullable    bool
	Format      string
	Description string
}
