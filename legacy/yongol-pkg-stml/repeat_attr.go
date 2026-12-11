//ff:func feature=stml type=parser control=sequence
//ff:what repeatAttr — data-min·data-max(반복 입력 묶음 항목 수) 읽기 함수를 만든다
package stml

import (
	"fmt"
	"strconv"
)

// repeatAttr returns the reader of data-min (max false) or data-max (max
// true): a non-negative item count of a fieldset data-field.
func repeatAttr(max bool) func(*decorator, *Element, Attr) {
	return func(d *decorator, el *Element, a Attr) {
		n, err := strconv.Atoi(a.Value)
		if err != nil || n < 0 {
			d.report(a.ValuePos, CodeValue, fmt.Sprintf("%s %q is not a count", a.Name, a.Value), "Use a whole number, 0 or more")
			return
		}
		if el.Repeat == nil {
			el.Repeat = &Repeat{}
		}
		if max {
			el.Repeat.Max = n
			return
		}
		el.Repeat.Min = n
	}
}
