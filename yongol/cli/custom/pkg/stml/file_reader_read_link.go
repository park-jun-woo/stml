//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readLink — data-link의 페이지 이름들을 읽는다
package stml

// readLink reads the page names of data-link.
func (r *fileReader) readLink(el *Element, a Attr) { el.Links = fieldRefs(a) }
