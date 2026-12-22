//ff:func feature=contract type=parser control=selection
//ff:what contractReader.schemaKey — 스키마 키 하나를 읽는다(type, $ref, properties, required, items, enum, nullable, format, description; 그 밖은 STP-015)
package stml

import "fmt"

// schemaKey reads one key of a schema into s.
func (r *contractReader) schemaKey(s *Schema, key, val *yamlNode) {
	switch key.Value {
	case "type":
		s.Type = r.scalar(val, "type")
	case "$ref":
		s.Ref = r.scalar(val, "$ref")
	case "properties":
		s.Properties, s.Order = r.schemaMap(val, "properties", false)
	case "required":
		s.Required = r.names(val, "required")
	case "items":
		s.Items = r.schema(val)
	case "enum":
		s.Enum = r.names(val, "enum")
	case "nullable":
		s.Nullable = r.flag(val, "nullable")
	case "format":
		s.Format = r.scalar(val, "format")
	case "description":
		s.Description = r.scalar(val, "description")
	default:
		r.report(key, CodeContractSyntax, fmt.Sprintf("unknown schema key %q", key.Value), "A schema uses type, $ref, properties, required, items, enum, nullable, format and description")
	}
}
