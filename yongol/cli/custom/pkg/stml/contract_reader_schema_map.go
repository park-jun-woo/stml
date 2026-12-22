//ff:func feature=contract type=parser control=iteration dimension=1
//ff:what contractReader.schemaMap — "이름: 스키마" 매핑(props, events, properties)을 읽는다(이름 규칙, 같은 이름 두 번은 진단)
package stml

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// schemaMap reads a mapping of name to schema. named requires block names
// (props and events are data-in and data-out names); property names are
// any text, as in OpenAPI.
func (r *contractReader) schemaMap(n *yamlNode, what string, named bool) (map[string]*Schema, []string) {
	out := map[string]*Schema{}
	var order []string
	if n.Kind != yaml.MappingNode {
		r.report(n, CodeContractSyntax, what+" must be a mapping of name: schema", what+":\n  title: {type: string}")
		return out, nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i]
		if problem := r.entryName(key, named, out); problem != "" {
			r.report(key, CodeContractSyntax, fmt.Sprintf("%s name %q %s", what, key.Value, problem), "Names are letters, digits, _ and -, start with a letter or _ and do not end with -")
			continue
		}
		out[key.Value] = r.schema(n.Content[i+1])
		order = append(order, key.Value)
	}
	return out, order
}
