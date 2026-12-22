//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readInvalidates — data-invalidates의 op 이름들을 읽는다
package stml

// readInvalidates reads the op names of data-invalidates.
func (r *fileReader) readInvalidates(el *Element, a Attr) { el.Invalidates = fieldRefs(a) }
