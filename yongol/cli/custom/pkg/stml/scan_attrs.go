//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what scanAttrs — 시작 태그 원문에서 속성마다 이름·값 바이트 범위를 찾는다(x/net/html 토크나이저와 같은 규칙)
package stml

// scanAttrs finds the byte span of every attribute in the raw bytes of a
// start tag. It follows the attribute rules of the golang.org/x/net/html
// tokenizer (readTag, readTagAttrKey, readTagAttrVal) so the attributes it
// finds are the ones the tokenizer reports, with their positions, which
// the tokenizer does not expose. A repeated name is kept every time (the
// tokenizer keeps only the first) so the caller can report it.
func scanAttrs(raw []byte) []attrSpan {
	var out []attrSpan
	i := indexAnyFrom(raw, 1, " \n\r\t\f/>")
	for {
		i = skipSpace(raw, i)
		if i >= len(raw) || raw[i] == '>' {
			return out
		}
		s := attrSpan{keyStart: i, keyEnd: scanAttrKey(raw, i), valStart: i, valEnd: i}
		scanAttrValue(raw, &s)
		if s.keyEnd > s.keyStart {
			out = append(out, s)
		}
		i = s.next
	}
}
