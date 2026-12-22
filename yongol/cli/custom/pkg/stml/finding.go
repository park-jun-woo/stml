//ff:type feature=stml type=model
//ff:what finding — 규칙 하나가 찾은 문제 하나(위치, 문구, 조언)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// finding is one problem a rule found; Check adds the rule's code.
type finding struct {
	Pos     diagnostic.Pos
	Message string
	Advice  string
}
