//ff:func feature=stml type=util control=iteration dimension=1
//ff:what pageActions — 사이트 모든 페이지의 data-action 요소와 그 페이지
package stml

// pageActions returns every data-action element of every page.
func pageActions(site *Site) []visit {
	var out []visit
	for _, v := range walkSite(site) {
		if v.Page != nil && v.El.Action != nil {
			out = append(out, v)
		}
	}
	return out
}
