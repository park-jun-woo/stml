//ff:type feature=stml type=model
//ff:what ErrorCase — data-on-error 하나(덮는 상태·코드 목록, 나머지 담당 여부, 위치)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// ErrorCase is one data-on-error element: the message it holds is shown
// when the action fails with one of Matches. A valueless data-on-error is
// the catch-all for every failure no other case matches.
type ErrorCase struct {
	Matches  []ErrorMatch
	CatchAll bool
	Pos      diagnostic.Pos // the attribute
}
