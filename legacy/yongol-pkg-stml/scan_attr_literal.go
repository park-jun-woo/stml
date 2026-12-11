//ff:func feature=stml type=parser control=selection
//ff:what scanAttrLiteral — '=' 뒤의 값(따옴표, 맨값, 빈 값) 범위를 찾는다
package stml

// scanAttrLiteral reads the value that starts at j: quoted with " or ',
// unquoted up to whitespace or '>', or empty when '>' follows the "=".
func scanAttrLiteral(raw []byte, j int, s *attrSpan) {
	switch q := byteAt(raw, j); q {
	case '>':
		s.valStart, s.valEnd, s.next = j, j, j
	case '"', '\'':
		end := indexAnyFrom(raw, j+1, string(q))
		s.valStart, s.valEnd, s.next = j+1, end, end+1
	default:
		end := indexAnyFrom(raw, j, " \n\r\t\f>")
		s.valStart, s.valEnd, s.next = j, end, end
	}
}
