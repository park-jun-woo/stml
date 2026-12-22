//ff:func feature=react type=generator control=sequence
//ff:what view.fetchKey — fetch의 queryKey 식(["Op", {인자 .data}])과 enabled·waiting 식
package react

import (
	"strings"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"
)

// fetchKey returns the query key of a fetch (the op name, then its raw
// argument values) with its enabled and waiting expressions.
func (v *view) fetchKey(el *stml.Element, op Op) (string, string, string, error) {
	if el.In == nil {
		return "[" + jsString(el.Name) + "]", "", "", nil
	}
	parts, err := v.argEntries(el.In.Entries, "", false)
	if err != nil {
		return "", "", "", err
	}
	enabled, waiting, err := v.fetchGate(el, op)
	key := "[" + jsString(el.Name) + ", { " + strings.Join(parts, ", ") + " }]"
	return key, enabled, waiting, err
}
