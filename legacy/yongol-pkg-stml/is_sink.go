//ff:func feature=stml type=util control=sequence
//ff:what isSink — data-capture 저장소 이름(auth.token, auth.refresh, auth.pending, auth.claims.<이름>)인가
package stml

// isSink reports whether v is a data-capture sink.
func isSink(v string) bool {
	return sinkRe.MatchString(v)
}
