//ff:func feature=stml type=util control=iteration dimension=1
//ff:what requiredSegments — 경로 마디 중 필수인 것의 이름
package stml

// requiredSegments returns the names of the required segments of segs.
func requiredSegments(segs []RouteSegment) []string {
	var out []string
	for _, s := range segs {
		if !s.Optional {
			out = append(out, s.Name)
		}
	}
	return out
}
