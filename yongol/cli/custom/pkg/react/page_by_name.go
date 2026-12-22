//ff:func feature=react type=util control=iteration dimension=1
//ff:what pageByName — 사이트에서 이름이 같은 페이지(없으면 nil)
package react

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/stml"

// pageByName returns the page called name, or nil.
func pageByName(site *stml.Site, name string) *stml.Page {
	for _, p := range site.Pages {
		if p.Name == name {
			return p
		}
	}
	return nil
}
