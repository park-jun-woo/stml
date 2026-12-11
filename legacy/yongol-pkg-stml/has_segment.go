//ff:func feature=stml type=util control=iteration dimension=1
//ff:what hasSegment — 경로 마디 목록에 그 이름이 있는가
package stml

// hasSegment reports whether segs has a segment named name.
func hasSegment(segs []RouteSegment, name string) bool {
	for _, s := range segs {
		if s.Name == name {
			return true
		}
	}
	return false
}
