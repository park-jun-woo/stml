//ff:type feature=stml type=model
//ff:what 예약 ctx 키 이름(route, query, current-claim, carry, env, session)
package stml

// The reserved ctx keys (GRAMMAR.md "ctx와 예약 키").
const (
	KeyRoute        = "route"
	KeyQuery        = "query"
	KeyCurrentClaim = "current-claim"
	KeyCarry        = "carry"
	KeyEnv          = "env"
	KeySession      = "session"
)
