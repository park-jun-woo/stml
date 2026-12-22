//ff:func feature=react type=util control=sequence
//ff:what isScalarSchema — 스키마가 스칼라(string, integer, number, boolean, enum)인가($ref·object·array는 아니다)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// isScalarSchema reports whether s is a scalar type.
func isScalarSchema(s *stml.Schema) bool {
	return s != nil && s.Ref == "" && s.Type != "object" && s.Type != "array"
}
