//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what unreadStrips — 요소의 data-strip-query 이름 중 페이지가 읽지 않는 것
package stml

import "fmt"

// unreadStrips reports every data-strip-query name of el not in reads.
func unreadStrips(el *Element, reads map[string]bool) []finding {
	var out []finding
	for _, q := range el.StripQuery {
		if !reads[q.Name] {
			out = append(out, finding{Pos: q.Pos, Message: fmt.Sprintf("data-strip-query %q is not a query this page reads", q.Name), Advice: "Name the query parameter the page reads (query.<name>)"})
		}
	}
	return out
}
