//ff:func feature=stml type=parser control=sequence
//ff:what blockParser.scalar — JSON 스칼라(글자, 수, true, false, null) 하나를 encoding/json으로 읽고 쓴 그대로 돌려준다
package stml

import (
	"encoding/json"
	"strings"
)

// scalar reads one JSON scalar with encoding/json (UseNumber) and returns
// it as written. Anything else (a bare word, a stray bracket) is an error.
func (p *blockParser) scalar() (string, error) {
	start := p.i
	dec := json.NewDecoder(strings.NewReader(p.src[p.i:]))
	dec.UseNumber()
	tok, err := dec.Token()
	if _, delim := tok.(json.Delim); err != nil || delim {
		return "", p.fail(start, `expected a ctx reference or a JSON value ("text", 1, true, false, null), got %s`, p.rest())
	}
	p.i += int(dec.InputOffset())
	return p.src[start:p.i], nil
}
