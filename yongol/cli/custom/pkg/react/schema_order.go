//ff:func feature=react type=util control=sequence
//ff:what schemaOrder — 객체 스키마 속성 이름 순서(쓴 순서, Order에 없는 것은 이름 순으로 뒤에)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// schemaOrder lists the property names of an object schema.
func schemaOrder(s *stml.Schema) []string {
	return orderedNames(s.Properties, s.Order)
}
