//ff:func feature=stml type=parser control=sequence
//ff:what readMatch — data-match(확인할 때 그대로 입력해야 하는 값의 원천)를 읽는다
package stml

import "fmt"

// matchKinds are the sources data-match may name.
var matchKinds = []SourceKind{SourceMe, SourceField, SourceItem, SourceRoute, SourceCarry}

// readMatch reads data-match.
func readMatch(d *decorator, el *Element, a Attr) {
	src, err := parseSource(a.Value, a.ValuePos, matchKinds)
	if err != nil {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("data-match: %s", err), "")
		return
	}
	el.Match = &src
}
