//ff:func feature=contract type=parser control=iteration dimension=1
//ff:what readContract — 계약 YAML(props, required, events)을 읽는다(YAML 문법, 모르는 키, 값 꼴, 스키마 규칙 진단)
package stml

import (
	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

// readContract reads the contract of component name from src. A YAML
// syntax error gives an empty contract; any other problem is reported and
// the rest is read.
func readContract(name, path string, src []byte) (*Contract, []diagnostic.Diagnostic) {
	c := &Contract{Name: name, File: path, Props: map[string]*Schema{}, Events: map[string]*Schema{}}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return c, []diagnostic.Diagnostic{parseDiag(yamlErrorPos(path, err), CodeContractSyntax, err.Error(), "Fix the YAML syntax")}
	}
	if len(doc.Content) == 0 {
		return c, nil
	}
	r := &contractReader{file: path, src: src}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		r.report(top, CodeContractSyntax, "a contract is a mapping with props, required and events", "Start with props:")
		return c, r.diags
	}
	for i := 0; i+1 < len(top.Content); i += 2 {
		r.topKey(c, top.Content[i], top.Content[i+1])
	}
	r.checkContract(c)
	return c, r.diags
}
