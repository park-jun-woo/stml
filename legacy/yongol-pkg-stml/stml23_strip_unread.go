//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml23StripUnread — data-strip-query가 지우는 쿼리를 이 페이지가 읽는가(권고)
package stml

// stml23StripUnread reports a data-strip-query name the page never reads
// as query.<name>: probably a typo, and the secret it meant to hide stays
// in the address bar.
func stml23StripUnread(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		reads := sourceNames(pageSources(p), SourceQuery)
		for _, el := range pageElements(p) {
			out = append(out, unreadStrips(el, reads)...)
		}
	}
	return out
}
