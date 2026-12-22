//ff:func feature=stml type=parser control=selection
//ff:what scanAttrValue — 속성 이름 뒤의 '=' 값 또는 '/'를 읽어 범위와 다음 위치를 채운다
package stml

// scanAttrValue reads what follows an attribute name: "=" and a value, a
// '/' (consumed, as the tokenizer does), or nothing.
func scanAttrValue(raw []byte, s *attrSpan) {
	j := skipSpace(raw, s.keyEnd)
	s.next = j
	switch byteAt(raw, j) {
	case '/':
		s.next = j + 1
	case '=':
		s.hasValue = true
		scanAttrLiteral(raw, skipSpace(raw, j+1), s)
	}
}
