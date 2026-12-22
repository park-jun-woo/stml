//ff:func feature=contract type=parser control=sequence
//ff:what contractReader.scalar — 값 하나여야 하는 노드의 글자(아니면 STP-015)
package stml

import "gopkg.in/yaml.v3"

// scalar returns the text of a node that must be a single value.
func (r *contractReader) scalar(n *yamlNode, what string) string {
	if n.Kind != yaml.ScalarNode {
		r.report(n, CodeContractSyntax, what+" takes a single value", "Write "+what+": <value>")
		return ""
	}
	return n.Value
}
