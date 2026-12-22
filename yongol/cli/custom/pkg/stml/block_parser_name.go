//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what blockParser.name — 따옴표 없는 이름(글자·숫자·_·-, 글자나 _로 시작, -로 끝나지 않음)을 읽는다
package stml

import (
	"unicode"
	"unicode/utf8"
)

// name reads an unquoted name: letters, digits, '_' and '-', starting with
// a letter or '_' and not ending with '-' (blockNameRe).
func (p *blockParser) name() (string, error) {
	start := p.i
	for p.i < len(p.src) {
		r, size := utf8.DecodeRuneInString(p.src[p.i:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			break
		}
		p.i += size
	}
	name := p.src[start:p.i]
	if name == "" {
		return "", p.fail(start, "expected a name, got %s", p.rest())
	}
	if !blockNameRe.MatchString(name) {
		return "", p.fail(start, "name %q must start with a letter or _ and must not end with -", name)
	}
	return name, nil
}
