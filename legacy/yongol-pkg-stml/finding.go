//ff:type feature=stml type=model
//ff:what finding — 탐지 함수가 찾은 위반 하나(위치, 메시지, 조언)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// finding is one violation a detector found.
type finding struct {
	Pos     diagnostic.Pos
	Message string
	Advice  string
}
