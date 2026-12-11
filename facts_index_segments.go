//ff:func feature=stml type=rule control=sequence
//ff:what facts.indexSegments — data-index 페이지 경로에 마디가 있으면 진단한다
package stml

import "fmt"

// indexSegments reports an index item whose page route has segments: the
// first screen is opened with none.
func (f *facts) indexSegments(it *SitemapItem) []finding {
	p := f.Pages[it.Page]
	if p == nil || len(routeParams(p.Route)) == 0 {
		return nil
	}
	return []finding{{it.Pos, fmt.Sprintf("data-index page %s has route %s with segments: a first screen is opened without values", p.Name, p.Route), "Mark a page without route segments"}}
}
