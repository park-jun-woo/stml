//ff:func feature=stml type=rule control=sequence
//ff:what ruleRedirectSegments — data-redirect 대상 페이지 경로에 마디가 있으면 진단한다(STV-030)
package stml

// ruleRedirectSegments reports redirects to a page whose route has
// segments: a redirect fills none.
func ruleRedirectSegments(f *facts) []finding { return f.each(f.redirectSegmentsAt) }
