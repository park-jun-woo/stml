//ff:func feature=contract type=parser control=selection
//ff:what contractReader.entryName — 매핑 이름 하나가 안 되는 까닭(글자 하나가 아님, 이름 규칙, 두 번), 되면 ""
package stml

import "gopkg.in/yaml.v3"

// entryName says why key cannot name an entry of seen: not a plain
// scalar, not a block name (when named), or written twice. "" when fine.
func (r *contractReader) entryName(key *yamlNode, named bool, seen map[string]*Schema) string {
	_, dup := seen[key.Value]
	switch {
	case key.Kind != yaml.ScalarNode || key.Value == "":
		return "is not a name"
	case named && !blockNameRe.MatchString(key.Value):
		return "breaks the name rule"
	case dup:
		return "is written twice"
	}
	return ""
}
