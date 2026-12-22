//ff:func feature=react type=generator control=iteration dimension=1
//ff:what enumType — enum 스키마를 리터럴 합집합 TS 형으로(string이면 따옴표, 수·불리언은 그대로)
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// enumType writes an enum as a union of literals. Values of a string (or
// untyped) enum are quoted; number and boolean enums keep the written text.
func enumType(s *stml.Schema) string {
	parts := make([]string, len(s.Enum))
	for i, v := range s.Enum {
		parts[i] = v
		if s.Type == "" || s.Type == "string" {
			parts[i] = jsString(v)
		}
	}
	return strings.Join(parts, " | ")
}
