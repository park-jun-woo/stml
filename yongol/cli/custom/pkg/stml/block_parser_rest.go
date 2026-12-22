//ff:func feature=stml type=util control=sequence
//ff:what blockParser.rest — 오류 문구용으로 남은 글을 짧게 따옴표로 묶는다(끝이면 "end of value")
package stml

import "strconv"

// rest quotes what is left of the value for an error message, cut to 20
// bytes.
func (p *blockParser) rest() string {
	r := p.src[min(p.i, len(p.src)):]
	if r == "" {
		return "the end of the value"
	}
	if len(r) > 20 {
		r = r[:20] + "..."
	}
	return strconv.Quote(r)
}
