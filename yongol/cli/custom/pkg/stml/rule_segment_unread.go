//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleSegmentUnread — 경로 마디를 페이지가 읽지 않으면 알린다(STL-007)
package stml

// ruleSegmentUnread reports route segments the page never reads.
func ruleSegmentUnread(f *facts) []finding {
	var out []finding
	for _, s := range f.Scopes {
		out = append(out, segmentsUnreadAt(s)...)
	}
	return out
}
