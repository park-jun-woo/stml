//ff:type feature=stml type=model
//ff:what RouteSegment — 경로 패턴의 파라미터 마디 하나(이름, 선택 여부)
package stml

// RouteSegment is one parameter segment of a route pattern: ":Name" is
// required, ":Name?" optional.
type RouteSegment struct {
	Name     string
	Optional bool
}
