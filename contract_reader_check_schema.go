//ff:func feature=contract type=rule control=selection
//ff:what contractReader.checkSchema — 스키마 하나의 형 규칙: type이나 $ref 하나만, 아는 type, $ref 꼴
package stml

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// checkSchema reports a schema with both type and $ref, with neither, with
// an unknown type, or with a $ref that is not #/components/schemas/<Name>.
func (r *contractReader) checkSchema(n *yaml.Node, s *Schema) {
	switch {
	case s.Ref != "" && s.Type != "":
		r.report(n, CodeContractSchema, "a schema takes $ref or type, not both", "Keep $ref (the OpenAPI schema decides the type) or drop it")
	case s.Ref == "" && s.Type == "":
		r.report(n, CodeContractSchema, "a schema needs type or $ref", "Write type: string (integer, number, boolean, object, array) or $ref")
	case s.Ref != "" && !schemaRefRe.MatchString(s.Ref):
		r.report(n, CodeContractSchema, fmt.Sprintf("$ref %q is not #/components/schemas/<Name>", s.Ref), "Point $ref at an OpenAPI component schema")
	case s.Type != "" && !schemaTypes[s.Type]:
		r.report(n, CodeContractSchema, fmt.Sprintf("unknown type %q", s.Type), "Use string, integer, number, boolean, object or array")
	}
}
