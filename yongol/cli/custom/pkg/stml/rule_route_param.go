//ff:func feature=stml type=rule control=sequence
//ff:what ruleRouteParam — 페이지가 읽는 route 마디가 그 페이지 경로에 있는지 본다(STV-028)
package stml

// ruleRouteParam reports ctx["route"]["X"] reads where X is no segment of
// the page's route.
func ruleRouteParam(f *facts) []finding { return f.eachUse(routeParamAt) }
