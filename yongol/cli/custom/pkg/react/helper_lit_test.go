//ff:func feature=react type=test-helper control=sequence
//ff:what lit — 시험용 JSON 리터럴 값
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// lit builds a literal value from its JSON text.
func lit(json string) stml.Value {
	return stml.Value{Kind: stml.ValueLiteral, Literal: json}
}
