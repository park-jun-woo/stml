//ff:func feature=react type=test-helper control=iteration dimension=1
//ff:what schemaObj — 시험용 object 스키마(이름·형 쌍 순서대로, required 목록)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// schemaObj builds an object schema; pairs are name, type, name, type ...
// A type starting with '#' is a $ref.
func schemaObj(required []string, pairs ...string) *stml.Schema {
	s := &stml.Schema{Type: "object", Properties: map[string]*stml.Schema{}, Required: required}
	for i := 0; i+1 < len(pairs); i += 2 {
		s.Properties[pairs[i]] = schemaOf(pairs[i+1])
		s.Order = append(s.Order, pairs[i])
	}
	return s
}
