//ff:type feature=stml type=model
//ff:what valueShape — 속성 값의 꼴(항목 하나의 정규식, 문구용 이름, 나눔표)
package stml

import "regexp"

// valueShape is the shape an attribute value takes: one item, or a list
// split by sep, where every item matches re.
type valueShape struct {
	re   *regexp.Regexp
	what string // for messages: what the value should be
	sep  string // "" one item, " " space list, "," comma list
}
