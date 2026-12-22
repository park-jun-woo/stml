//ff:func feature=contract type=parser control=sequence
//ff:what contractReader.flag — true·false여야 하는 노드의 값(아니면 STP-015)
package stml

import "gopkg.in/yaml.v3"

// flag returns the value of a node that must be true or false.
func (r *contractReader) flag(n *yamlNode, what string) bool {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!bool" {
		r.report(n, CodeContractSyntax, what+" takes true or false", "Write "+what+": true")
		return false
	}
	return n.Value == "true"
}
