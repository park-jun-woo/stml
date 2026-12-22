//ff:func feature=react type=util control=selection
//ff:what isReserved — 예약 ctx 키(route, query, current-claim, carry, env, session)인가
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// isReserved reports whether key is one of the reserved ctx keys.
func isReserved(key string) bool {
	switch key {
	case stml.KeyRoute, stml.KeyQuery, stml.KeyCurrentClaim, stml.KeyCarry, stml.KeyEnv, stml.KeySession:
		return true
	}
	return false
}
