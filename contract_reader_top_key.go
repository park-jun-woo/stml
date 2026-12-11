//ff:func feature=contract type=parser control=selection
//ff:what contractReader.topKey — 계약 최상위 키 하나(props, required, events; 그 밖은 STP-015)
package stml

import "fmt"

// topKey reads one top-level key of the contract.
func (r *contractReader) topKey(c *Contract, key, val *yamlNode) {
	switch key.Value {
	case "props":
		c.Props, c.PropOrder = r.schemaMap(val, "props", true)
	case "required":
		c.Required = r.names(val, "required")
	case "events":
		c.Events, c.EventOrder = r.schemaMap(val, "events", true)
	default:
		r.report(key, CodeContractSyntax, fmt.Sprintf("unknown contract key %q", key.Value), "A contract has props, required and events only")
	}
}
