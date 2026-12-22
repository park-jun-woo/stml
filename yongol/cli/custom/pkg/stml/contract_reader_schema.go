//ff:func feature=contract type=parser control=iteration dimension=1
//ff:what contractReader.schema — 스키마 매핑 하나를 읽고($ref·type 규칙, required가 properties에 있는지) 검사한다
package stml

import (
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"
)

// schema reads one schema: a mapping of the JSON Schema subset keys.
func (r *contractReader) schema(n *yamlNode) *Schema {
	s := &Schema{Pos: r.pos(n)}
	if n.Kind != yaml.MappingNode {
		r.report(n, CodeContractSyntax, "a schema is a mapping, e.g. {type: string} or {$ref: \"#/components/schemas/User\"}", "Write the schema as a mapping")
		return s
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		r.schemaKey(s, n.Content[i], n.Content[i+1])
	}
	r.checkSchema(n, s)
	for _, name := range s.Required {
		if !slices.Contains(s.Order, name) {
			r.report(n, CodeContractSchema, fmt.Sprintf("required property %q is not in properties", name), "List it under properties or drop it from required")
		}
	}
	return s
}
