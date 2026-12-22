//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what scanAttrKey — 속성 이름이 끝나는 위치(첫 글자 '='는 이름에 넣는다)
package stml

import "strings"

// scanAttrKey returns where the attribute name starting at i ends: at
// whitespace, '/', '>' or '='. An '=' as the very first character belongs
// to the name (WHATWG 13.2.5.32).
func scanAttrKey(raw []byte, i int) int {
	j := i
	for ; j < len(raw); j++ {
		if raw[j] == '=' && j == i {
			continue
		}
		if strings.IndexByte(" \n\r\t\f/>=", raw[j]) >= 0 {
			return j
		}
	}
	return j
}
