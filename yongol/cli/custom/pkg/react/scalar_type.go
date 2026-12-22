//ff:func feature=react type=generator control=selection
//ff:what scalarType — 스칼라 스키마 형 이름을 TS 형으로(integer·number → number, 모르면 unknown)
package react

// scalarType maps a JSON Schema scalar type to TypeScript.
func scalarType(t string) string {
	switch t {
	case "string":
		return "string"
	case "integer", "number":
		return "number"
	case "boolean":
		return "boolean"
	default:
		return "unknown"
	}
}
