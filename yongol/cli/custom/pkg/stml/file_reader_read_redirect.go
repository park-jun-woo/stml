//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readRedirect — data-redirect의 페이지 이름을 읽는다
package stml

// readRedirect reads the page name of data-redirect.
func (r *fileReader) readRedirect(el *Element, a Attr) {
	el.Redirect = &Ref{Name: a.Value, Pos: a.ValuePos}
}
