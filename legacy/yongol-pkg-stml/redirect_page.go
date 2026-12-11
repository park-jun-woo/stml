//ff:func feature=stml type=util control=sequence
//ff:what redirectPage — 요소의 data-redirect가 페이지 이름일 때 그 페이지(고정 경로·모르는 이름이면 nil)
package stml

import "strings"

// redirectPage returns the page el's page-name data-redirect names, or nil
// for a static path, an unknown page or no redirect.
func redirectPage(site *Site, el *Element) *Page {
	if el.Redirect == nil || strings.HasPrefix(el.Redirect.Name, "/") {
		return nil
	}
	return site.Page(el.Redirect.Name)
}
