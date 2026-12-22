//ff:func feature=react type=test-helper control=iteration dimension=1
//ff:what elementNamed — 요소 목록에서 이름(op·컴포넌트)이 같은 첫 요소
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// elementNamed returns the first element with the given name, or nil.
func elementNamed(elements []*stml.Element, name string) *stml.Element {
	for _, el := range elements {
		if el.Name == name {
			return el
		}
	}
	return nil
}
