//ff:func feature=stml type=util control=sequence
//ff:what blockParser.peek — 지금 바이트, 끝이면 0
package stml

// peek returns the byte at the read offset, or 0 at the end.
func (p *blockParser) peek() byte {
	if p.i < len(p.src) {
		return p.src[p.i]
	}
	return 0
}
