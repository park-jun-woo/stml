//ff:func feature=stml type=parser control=sequence
//ff:what readDefaultSort — data-default-sort "키 asc|desc"를 읽는다
package stml

import (
	"fmt"
	"strings"
)

// readDefaultSort reads data-default-sort: the sort applied when the URL
// has no sort query.
func readDefaultSort(d *decorator, el *Element, a Attr) {
	words := fieldPieces(a.Value)
	if len(words) != 2 || !isQueryName(words[0].text) || (words[1].text != "asc" && words[1].text != "desc") {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("data-default-sort %q is not \"<key> asc|desc\"", strings.TrimSpace(a.Value)), "")
		return
	}
	el.DefaultSort = &SortOrder{Key: Ref{Name: words[0].text, Pos: posIn(a, words[0].off)}, Desc: words[1].text == "desc"}
}
