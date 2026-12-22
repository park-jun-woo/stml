//ff:func feature=contract type=parser control=iteration dimension=1
//ff:what contractReader.names — 값 목록이어야 하는 노드(required, enum)의 글자들(아니면 STP-015)
package stml

import "gopkg.in/yaml.v3"

// names returns the values of a node that must be a list of single
// values.
func (r *contractReader) names(n *yamlNode, what string) []string {
	if n.Kind != yaml.SequenceNode {
		r.report(n, CodeContractSyntax, what+" takes a list", "Write "+what+": [a, b]")
		return nil
	}
	var out []string
	for _, item := range n.Content {
		out = append(out, r.scalar(item, what+" item"))
	}
	return out
}
