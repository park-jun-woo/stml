//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what readOnError — data-on-error 값(빈 값 = 나머지, 또는 "상태[:코드]" 목록)을 읽는다
package stml

import (
	"fmt"
	"regexp"
	"strconv"
)

// errorMatchRe is one "<status>[:<code>]" item.
var errorMatchRe = regexp.MustCompile(`^([45][0-9][0-9])(?::([A-Za-z0-9_.-]+))?$`)

// readOnError reads data-on-error: valueless is the catch-all, otherwise a
// space-separated list of statuses (400..599), each optionally with the
// error code of the response body.
func readOnError(d *decorator, el *Element, a Attr) {
	ec := &ErrorCase{CatchAll: a.Value == "", Pos: a.Pos}
	for _, p := range fieldPieces(a.Value) {
		m := errorMatchRe.FindStringSubmatch(p.text)
		if m == nil {
			d.report(posIn(a, p.off), CodeValue, fmt.Sprintf("data-on-error item %q is not \"<status>[:<code>]\"", p.text), "Use an HTTP status 400..599, e.g. 409 or 409:email_taken")
			continue
		}
		status, _ := strconv.Atoi(m[1])
		ec.Matches = append(ec.Matches, ErrorMatch{Status: status, Code: m[2], Pos: posIn(a, p.off)})
	}
	el.OnError = ec
}
