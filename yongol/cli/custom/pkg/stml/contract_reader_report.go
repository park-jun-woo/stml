//ff:func feature=contract type=util control=sequence
//ff:what contractReader.report — YAML 노드 위치에 parse 진단 하나를 쌓는다
package stml

import (
	"gopkg.in/yaml.v3"
)

// report appends one parse diagnostic at node n.
func (r *contractReader) report(n *yaml.Node, code, msg, advice string) {
	r.diags = append(r.diags, parseDiag(r.pos(n), code, msg, advice))
}
