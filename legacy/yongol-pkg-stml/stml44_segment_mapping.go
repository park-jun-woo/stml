//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml44SegmentMapping — 링크·이동 대상 경로의 마디를 짝 목록이 바르게 채우는가(없는 마디, 빠진 필수 마디, 모호한 생략, 쓸 수 없는 route.*)
package stml

// stml44SegmentMapping reports a link or redirect whose bindings do not
// fill the target page's route (legacy TM-32, TM-33 and their sitemap
// group form): see mappingFindings.
func stml44SegmentMapping(site *Site) []finding {
	var out []finding
	for _, m := range paramMappings(site) {
		out = append(out, mappingFindings(m)...)
	}
	return out
}
