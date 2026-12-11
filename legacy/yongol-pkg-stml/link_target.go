//ff:func feature=stml type=util control=sequence
//ff:what linkTarget — 요소의 data-link 대상 페이지(없거나 모르는 이름이면 nil)
package stml

// linkTarget returns the page el's data-link names, or nil.
func linkTarget(site *Site, el *Element) *Page {
	if el.Link == nil {
		return nil
	}
	return site.Page(el.Link.Name)
}
