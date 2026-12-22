//ff:func feature=stml type=util control=iteration dimension=1
//ff:what blockParser.skipSpace — 공백(스페이스, 탭, 줄바꿈)을 건너뛴다
package stml

import "strings"

// skipSpace moves past whitespace, line breaks included.
func (p *blockParser) skipSpace() {
	for p.i < len(p.src) && strings.IndexByte(" \t\r\n\f", p.src[p.i]) >= 0 {
		p.i++
	}
}
